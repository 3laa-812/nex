package wsgateway

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"
)

// Options configures a Gateway.
type Options struct {
	Log            *slog.Logger
	Rooms          Rooms
	Tickets        Tickets
	Bus            Bus
	Presence       PresenceStore
	Online         OnlineTracker
	Clock          func() time.Time
	OriginPatterns []string
	// InsecureSkipVerify disables Origin checks. Tests use it; production sets
	// OriginPatterns from the CORS allow list.
	InsecureSkipVerify bool
	// OnConnect is called when a WebSocket connection is established.
	OnConnect func()
	// OnDisconnect is called when a WebSocket connection closes.
	OnDisconnect func()
}

// Gateway serves WebSocket connections and routes room events.
type Gateway struct {
	log          *slog.Logger
	rooms        Rooms
	tickets      Tickets
	bus          Bus
	presence     PresenceStore
	online       OnlineTracker
	now          func() time.Time
	origin       []string
	skipOrigin   bool
	onConnect    func()
	onDisconnect func()

	mu      sync.Mutex
	hubs    map[string]*hub
	refs    map[string]int
	unsubs  map[string]func()
	cancels map[string]context.CancelFunc

	connsMu sync.Mutex
	byUser  map[uuid.UUID]map[*client]struct{}
	pending map[uuid.UUID]int
	clients map[*client]struct{}

	draining atomic.Bool
	wg       sync.WaitGroup
}

// NewGateway creates a Gateway.
func NewGateway(opts Options) *Gateway {
	g := &Gateway{
		log:          opts.Log,
		rooms:        opts.Rooms,
		tickets:      opts.Tickets,
		bus:          opts.Bus,
		presence:     opts.Presence,
		online:       opts.Online,
		now:          opts.Clock,
		origin:       opts.OriginPatterns,
		skipOrigin:   opts.InsecureSkipVerify,
		onConnect:    opts.OnConnect,
		onDisconnect: opts.OnDisconnect,
		hubs:         map[string]*hub{},
		refs:         map[string]int{},
		unsubs:       map[string]func(){},
		cancels:      map[string]context.CancelFunc{},
		byUser:       map[uuid.UUID]map[*client]struct{}{},
		pending:      map[uuid.UUID]int{},
		clients:      map[*client]struct{}{},
	}
	if g.log == nil {
		g.log = slog.New(slog.DiscardHandler)
	}
	if g.now == nil {
		g.now = func() time.Time { return time.Now().UTC() }
	}
	if g.presence == nil {
		g.presence = noopPresence{}
	}
	return g
}

// ServeHTTP handles GET /v1?ticket=... (and /ws?ticket=...).
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.wg.Add(1)
	defer g.wg.Done()
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if g.draining.Load() {
		http.Error(w, "service restarting", http.StatusServiceUnavailable)
		return
	}
	value := r.URL.Query().Get("ticket")
	claim, err := g.tickets.Redeem(r.Context(), value)
	if err != nil {
		http.Error(w, "invalid or expired ticket", http.StatusUnauthorized)
		return
	}
	if !g.reserve(claim.UserID) {
		http.Error(w, "too many connections", http.StatusTooManyRequests)
		return
	}
	// A room ticket is only a proof of the join call; membership is re-checked
	// here so a user removed from the room cannot open the socket with a
	// ticket that is still within its 60 second life.
	if claim.RoomID != nil {
		member, err := g.rooms.IsMember(r.Context(), *claim.RoomID, claim.UserID)
		if err != nil || !member {
			g.unpend(claim.UserID)
			if err != nil {
				http.Error(w, "could not check room membership", http.StatusServiceUnavailable)
			} else {
				http.Error(w, "not a member of this room", http.StatusForbidden)
			}
			return
		}
	}
	acceptOpts := &websocket.AcceptOptions{
		OriginPatterns:     g.origin,
		InsecureSkipVerify: g.skipOrigin,
	}
	ws, err := websocket.Accept(w, r, acceptOpts)
	if err != nil {
		g.unpend(claim.UserID)
		return
	}
	ws.SetReadLimit(MaxFrameBytes)

	ctx, cancel := context.WithCancel(r.Context())
	c := &client{
		gw:       g,
		userID:   claim.UserID,
		conn:     ws,
		cancel:   cancel,
		send:     make(chan Envelope, SendBuffer),
		resync:   make(chan struct{}, 1),
		drain:    make(chan struct{}),
		channels: map[string]struct{}{},
	}
	g.addClient(c)
	if g.online != nil {
		octx, ocancel := context.WithTimeout(ctx, 2*time.Second)
		if err := g.online.Connect(octx, c.userID); err != nil {
			g.log.WarnContext(octx, "ws online connect failed", "err", err)
		}
		ocancel()
	}

	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		c.writeLoop(ctx)
	}()

	// The ticket for a room socket auto-subscribes that room.
	if claim.RoomID != nil {
		g.subscribe(ctx, c, RoomChannel(*claim.RoomID), nil)
	}
	c.readLoop(ctx)

	c.cancel()
	_ = ws.CloseNow()
	<-writerDone

	cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(r.Context()), 2*time.Second)
	for _, ch := range c.channelList() {
		g.unsubscribe(cleanupCtx, c, ch)
	}
	if g.online != nil {
		if err := g.online.Disconnect(cleanupCtx, c.userID); err != nil {
			g.log.WarnContext(cleanupCtx, "ws online disconnect failed", "err", err)
		}
	}
	g.removeClient(c)
	g.log.InfoContext(cleanupCtx, "ws connection closed", "user_id", c.userID.String())
	cleanupCancel()
}

// Drain tells every connection to reconnect elsewhere and closes it with 1012.
func (g *Gateway) Drain() {
	if !g.draining.CompareAndSwap(false, true) {
		return
	}
	g.connsMu.Lock()
	list := make([]*client, 0, len(g.clients))
	for c := range g.clients {
		list = append(list, c)
	}
	g.connsMu.Unlock()
	for _, c := range list {
		c.drainOnce.Do(func() { close(c.drain) })
	}
}

// Wait waits for all connection handlers to finish.
func (g *Gateway) Wait() { g.wg.Wait() }

func (g *Gateway) reserve(userID uuid.UUID) bool {
	g.connsMu.Lock()
	defer g.connsMu.Unlock()
	if len(g.byUser[userID])+g.pending[userID] >= MaxConnsPerUser {
		return false
	}
	g.pending[userID]++
	return true
}

func (g *Gateway) unpend(userID uuid.UUID) {
	g.connsMu.Lock()
	defer g.connsMu.Unlock()
	if g.pending[userID] <= 1 {
		delete(g.pending, userID)
		return
	}
	g.pending[userID]--
}

func (g *Gateway) addClient(c *client) {
	g.connsMu.Lock()
	// Guard against a duplicate add so the connect callback (and the metric
	// it drives) fires at most once per client.
	if _, ok := g.clients[c]; ok {
		g.connsMu.Unlock()
		return
	}
	if g.pending[c.userID] <= 1 {
		delete(g.pending, c.userID)
	} else {
		g.pending[c.userID]--
	}
	if g.byUser[c.userID] == nil {
		g.byUser[c.userID] = map[*client]struct{}{}
	}
	g.byUser[c.userID][c] = struct{}{}
	g.clients[c] = struct{}{}
	// A connection that was still being accepted when Drain took its list of
	// clients would otherwise never be told to reconnect.
	if g.draining.Load() {
		c.drainOnce.Do(func() { close(c.drain) })
	}
	g.connsMu.Unlock()
	if g.onConnect != nil {
		g.onConnect()
	}
}

func (g *Gateway) removeClient(c *client) {
	g.connsMu.Lock()
	// Guard against a duplicate remove so the disconnect callback (and the
	// metric it drives) fires at most once per client.
	if _, ok := g.clients[c]; !ok {
		g.connsMu.Unlock()
		return
	}
	delete(g.clients, c)
	if set := g.byUser[c.userID]; set != nil {
		delete(set, c)
		if len(set) == 0 {
			delete(g.byUser, c.userID)
		}
	}
	g.connsMu.Unlock()
	if g.onDisconnect != nil {
		g.onDisconnect()
	}
}

func (g *Gateway) subscribe(parent context.Context, c *client, ch string, lastSeq *int64) {
	fresh := c.addChannel(ch)
	if fresh {
		g.subscribeHub(parent, c, ch)
	}
	if roomID, ok := parseRoomChannel(ch); ok {
		ctx, cancel := context.WithTimeout(parent, 2*time.Second)
		defer cancel()
		if fresh {
			joined, err := g.presence.Join(ctx, roomID, c.userID)
			if err != nil {
				g.log.WarnContext(ctx, "ws presence join failed", "err", err)
			}
			if joined {
				g.publishPresence(ctx, roomID, []string{c.userID.String()}, nil)
			}
		}
		// A room ticket already subscribed the channel; an explicit sub with
		// lastSeq still replays the gap.
		if lastSeq != nil {
			msgs, err := g.rooms.ListMessages(ctx, c.userID, roomID, *lastSeq, ReplayLimit)
			if err != nil {
				g.log.WarnContext(ctx, "ws replay failed", "err", err)
				c.trySend(envelopeError("replay_failed", "Could not replay messages."))
			} else {
				for _, m := range msgs {
					c.trySend(messageEnvelope(ch, m))
				}
			}
		}
	}
}

func (g *Gateway) unsubscribe(ctx context.Context, c *client, ch string) {
	if !c.removeChannel(ch) {
		return
	}
	if roomID, ok := parseRoomChannel(ch); ok {
		left, err := g.presence.Leave(ctx, roomID, c.userID)
		if err != nil {
			g.log.WarnContext(ctx, "ws presence leave failed", "err", err)
		}
		if left {
			g.publishPresence(ctx, roomID, nil, []string{c.userID.String()})
		}
	}
	g.leaveHub(c, ch)
}

func (g *Gateway) publishPresence(ctx context.Context, roomID uuid.UUID, joined, left []string) {
	ch := RoomChannel(roomID)
	env := Envelope{
		T:  "presence",
		Ch: ch,
		D:  mustRaw(PresenceData{Joined: joined, Left: left}),
	}
	payload, _ := json.Marshal(env)
	if err := g.bus.Publish(ctx, ch, payload); err != nil {
		g.log.WarnContext(ctx, "ws presence publish failed", "err", err)
	}
}

func (g *Gateway) subscribeHub(parent context.Context, c *client, ch string) {
	g.mu.Lock()
	g.refs[ch]++
	h := g.hubs[ch]
	if h == nil {
		h = newHub()
		base := context.WithoutCancel(parent)
		h.onEvict = func(c *client) {
			ctx, cancel := context.WithTimeout(base, 2*time.Second)
			defer cancel()
			g.unsubscribe(ctx, c, ch)
		}
		g.hubs[ch] = h
		subCtx, cancel := context.WithCancel(context.WithoutCancel(parent))
		g.cancels[ch] = cancel
		unsub, err := g.bus.Subscribe(subCtx, ch, func(payload []byte) {
			var env Envelope
			if err := json.Unmarshal(payload, &env); err != nil {
				return
			}
			g.mu.Lock()
			target := g.hubs[ch]
			g.mu.Unlock()
			if target == nil {
				return
			}
			select {
			case target.publish <- env:
			case <-target.done:
			}
		})
		if err != nil {
			g.log.WarnContext(subCtx, "ws bus subscribe failed", "channel", ch, "err", err)
			if unsub != nil {
				unsub()
			}
			cancel()
		} else if unsub != nil {
			g.unsubs[ch] = unsub
		}
	}
	done := make(chan struct{})
	select {
	case h.join <- joinReq{client: c, done: done}:
	case <-h.done:
	}
	select {
	case <-done:
	case <-h.done:
	}
	g.mu.Unlock()
}

func (g *Gateway) leaveHub(c *client, ch string) {
	g.mu.Lock()
	h := g.hubs[ch]
	var unsub func()
	var cancel context.CancelFunc
	if h != nil {
		done := make(chan struct{})
		select {
		case h.leave <- joinReq{client: c, done: done}:
		case <-h.done:
		}
		select {
		case <-done:
		case <-h.done:
		}
		g.refs[ch]--
		if g.refs[ch] <= 0 {
			delete(g.hubs, ch)
			delete(g.refs, ch)
			select {
			case h.stop <- struct{}{}:
			case <-h.done:
			}
			<-h.done
			unsub = g.unsubs[ch]
			cancel = g.cancels[ch]
			delete(g.unsubs, ch)
			delete(g.cancels, ch)
		}
	}
	g.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if unsub != nil {
		unsub()
	}
}

func (g *Gateway) heartbeat(parent context.Context, c *client) {
	ctx, cancel := context.WithTimeout(parent, 2*time.Second)
	defer cancel()
	if g.online != nil {
		if err := g.online.Touch(ctx, c.userID); err != nil {
			g.log.DebugContext(ctx, "ws online touch failed", "err", err)
		}
	}
	for _, ch := range c.channelList() {
		if roomID, ok := parseRoomChannel(ch); ok {
			if err := g.presence.Heartbeat(ctx, roomID, c.userID); err != nil {
				g.log.DebugContext(ctx, "ws presence heartbeat failed", "err", err)
			}
		}
	}
}

type joinReq struct {
	client *client
	done   chan struct{}
}

type hub struct {
	join    chan joinReq
	leave   chan joinReq
	publish chan Envelope
	stop    chan struct{}
	done    chan struct{}
	// onEvict finishes the bookkeeping for a client the hub stopped serving.
	// It is set before the first join and runs outside the hub goroutine.
	onEvict func(*client)
}

func newHub() *hub {
	h := &hub{
		join:    make(chan joinReq, SendBuffer),
		leave:   make(chan joinReq, SendBuffer),
		publish: make(chan Envelope, SendBuffer),
		stop:    make(chan struct{}, 1),
		done:    make(chan struct{}),
	}
	go h.run()
	return h
}

// run is the room actor: it owns the local subscriber set, so no locks are
// needed to broadcast.
func (h *hub) run() {
	defer close(h.done)
	clients := map[*client]struct{}{}
	for {
		select {
		case req := <-h.join:
			clients[req.client] = struct{}{}
			close(req.done)
		case req := <-h.leave:
			delete(clients, req.client)
			close(req.done)
		case ev := <-h.publish:
			if ev.T == frameEvict {
				h.evict(clients, ev)
				continue
			}
			for c := range clients {
				if !c.trySend(ev) {
					// Slow consumer: drop it from this hub and ask its writer
					// to send resync and close the socket.
					delete(clients, c)
					c.triggerResync()
				}
			}
		case <-h.stop:
			return
		}
	}
}

// evict runs inside the hub goroutine, so nothing published after the eviction
// can reach an evicted client.
func (h *hub) evict(clients map[*client]struct{}, ev Envelope) {
	var d evictData
	if err := json.Unmarshal(ev.D, &d); err != nil {
		return
	}
	notice := envelopeError("removed", "You are no longer a member of this room.")
	if d.UserID == "" {
		notice = envelopeError("room_closed", "The room was closed.")
	}
	notice.Ch = ev.Ch
	for c := range clients {
		if d.UserID != "" && c.userID.String() != d.UserID {
			continue
		}
		delete(clients, c)
		c.trySend(notice)
		if h.onEvict != nil {
			go h.onEvict(c)
		}
	}
}

type client struct {
	gw     *Gateway
	userID uuid.UUID
	conn   *websocket.Conn
	cancel context.CancelFunc
	send   chan Envelope
	resync chan struct{}
	drain  chan struct{}

	drainOnce sync.Once
	limiter   tokenBucket

	subMu    sync.Mutex
	channels map[string]struct{}
}

func (c *client) addChannel(ch string) bool {
	c.subMu.Lock()
	defer c.subMu.Unlock()
	if _, ok := c.channels[ch]; ok {
		return false
	}
	c.channels[ch] = struct{}{}
	return true
}

func (c *client) removeChannel(ch string) bool {
	c.subMu.Lock()
	defer c.subMu.Unlock()
	if _, ok := c.channels[ch]; !ok {
		return false
	}
	delete(c.channels, ch)
	return true
}

func (c *client) channelList() []string {
	c.subMu.Lock()
	defer c.subMu.Unlock()
	out := make([]string, 0, len(c.channels))
	for ch := range c.channels {
		out = append(out, ch)
	}
	return out
}

func (c *client) trySend(env Envelope) bool {
	select {
	case c.send <- env:
		return true
	default:
		return false
	}
}

func (c *client) sendError(code, message string) {
	c.trySend(envelopeError(code, message))
}

func envelopeError(code, message string) Envelope {
	return Envelope{T: "error", D: mustRaw(ErrorData{Code: code, Message: message})}
}

func (c *client) triggerResync() {
	select {
	case c.resync <- struct{}{}:
	default:
	}
}

func (c *client) writeLoop(ctx context.Context) {
	ticker := time.NewTicker(HeartbeatInterval)
	defer ticker.Stop()
	write := func(env Envelope) error {
		b, err := json.Marshal(env)
		if err != nil {
			return err
		}
		wctx, cancel := context.WithTimeout(ctx, writeTimeout)
		defer cancel()
		return c.conn.Write(wctx, websocket.MessageText, b)
	}
	for {
		select {
		case env := <-c.send:
			if err := write(env); err != nil {
				c.cancel()
				return
			}
		case <-c.resync:
			_ = write(Envelope{T: "resync"})
			_ = c.conn.Close(websocket.StatusPolicyViolation, slowConsumerReason)
			c.cancel()
			return
		case <-c.drain:
			_ = write(Envelope{T: "reconnect", D: mustRaw(ReconnectData{DelayMs: reconnectDelay()})})
			_ = c.conn.Close(websocket.StatusServiceRestart, drainReason)
			c.cancel()
			return
		case <-ticker.C:
			c.gw.heartbeat(ctx, c)
		case <-ctx.Done():
			return
		}
	}
}

func (c *client) readLoop(ctx context.Context) {
	for {
		typ, data, err := c.conn.Read(ctx)
		if err != nil {
			return
		}
		if typ != websocket.MessageText {
			c.sendError("invalid_frame", "Only text frames are supported.")
			continue
		}
		var env Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			c.sendError("invalid_json", "Frame is not valid JSON.")
			continue
		}
		if !c.limiter.allow(c.gw.now()) {
			c.sendError("rate_limited", "Too many messages.")
			continue
		}
		c.handle(ctx, env)
	}
}

func (c *client) handle(parent context.Context, env Envelope) {
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	switch env.T {
	case "ping":
		c.gw.heartbeat(ctx, c)
	case "ack":
		// Delivery acknowledgements are advisory at this milestone.
	case "sub":
		c.gw.handleSub(ctx, c, env)
	case "unsub":
		if env.Ch == "" {
			c.sendError("invalid_channel", "Channel is required.")
			return
		}
		c.gw.unsubscribe(ctx, c, env.Ch)
	case "msg":
		c.gw.handleMsg(ctx, c, env)
	default:
		c.sendError("unknown_type", "Unknown frame type.")
	}
}

func (g *Gateway) handleSub(ctx context.Context, c *client, env Envelope) {
	var d SubscribeData
	if len(env.D) > 0 {
		if err := json.Unmarshal(env.D, &d); err != nil {
			c.sendError("invalid_payload", "Subscribe payload is invalid.")
			return
		}
	}
	if _, ok := parseUserChannel(env.Ch); ok {
		if env.Ch != UserChannel(c.userID) {
			c.sendError("forbidden", "You cannot subscribe to this channel.")
			return
		}
		g.subscribe(ctx, c, env.Ch, nil)
		return
	}
	roomID, ok := parseRoomChannel(env.Ch)
	if !ok {
		c.sendError("invalid_channel", "Unknown channel.")
		return
	}
	member, err := g.rooms.IsMember(ctx, roomID, c.userID)
	if err != nil {
		g.log.WarnContext(ctx, "ws membership check failed", "err", err)
		c.sendError("internal_error", "Could not check room membership.")
		return
	}
	if !member {
		c.sendError("forbidden", "You are not a member of this room.")
		return
	}
	g.subscribe(ctx, c, env.Ch, d.LastSeq)
}

func (g *Gateway) handleMsg(ctx context.Context, c *client, env Envelope) {
	roomID, ok := parseRoomChannel(env.Ch)
	if !ok {
		c.sendError("invalid_channel", "Messages must target a room channel.")
		return
	}
	var d MessageData
	if err := json.Unmarshal(env.D, &d); err != nil {
		c.sendError("invalid_payload", "Message payload is invalid.")
		return
	}
	switch d.Kind {
	case "":
		d.Kind = "chat"
	case "chat", "goal", "checkin":
	default:
		c.sendError("invalid_message", "Unsupported message kind.")
		return
	}
	clientID := uuid.Nil
	if d.ClientID != "" {
		parsed, err := uuid.Parse(d.ClientID)
		if err != nil {
			c.sendError("invalid_payload", "clientId is not a UUID.")
			return
		}
		clientID = parsed
	}
	msg, err := g.rooms.SendMessage(ctx, c.userID, roomID, d.Kind, d.Body, clientID)
	if err != nil {
		switch {
		case errors.Is(err, ErrForbidden):
			c.sendError("forbidden", "You cannot send messages in this room.")
		case errors.Is(err, ErrInvalidMessage):
			c.sendError("invalid_message", "Message is not valid.")
		case errors.Is(err, ErrRoomNotFound):
			c.sendError("not_found", "The room does not exist.")
		default:
			g.log.WarnContext(ctx, "ws send message failed", "err", err)
			c.sendError("internal_error", "Could not send the message.")
		}
		return
	}
	out := messageEnvelope(env.Ch, msg)
	payload, _ := json.Marshal(out)
	if err := g.bus.Publish(ctx, env.Ch, payload); err != nil {
		g.log.WarnContext(ctx, "ws publish failed", "err", err)
		c.sendError("unavailable", "Realtime fan-out is not available.")
	}
}

// tokenBucket is the per-connection rate limit: RateBurst tokens, refilled at
// RatePerSecond.
type tokenBucket struct {
	tokens float64
	last   time.Time
}

func (b *tokenBucket) allow(now time.Time) bool {
	if b.last.IsZero() {
		b.tokens = RateBurst
	} else if elapsed := now.Sub(b.last).Seconds(); elapsed > 0 {
		b.tokens += elapsed * RatePerSecond
		if b.tokens > RateBurst {
			b.tokens = RateBurst
		}
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// reconnectDelay returns a jittered delay between 500 ms and 2000 ms so a
// drained node's clients do not all reconnect at the same instant.
func reconnectDelay() int {
	var buf [2]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return 1000
	}
	return 500 + int(binary.BigEndian.Uint16(buf[:])%1500)
}

type noopPresence struct{}

func (noopPresence) Join(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return true, nil
}

func (noopPresence) Leave(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return true, nil
}
func (noopPresence) Heartbeat(context.Context, uuid.UUID, uuid.UUID) error { return nil }
