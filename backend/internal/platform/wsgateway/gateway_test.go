package wsgateway

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"
	"go.uber.org/goleak"

	"github.com/3laa-812/nex/backend/internal/platform/wsticket"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

type fakeTickets struct {
	mu     sync.Mutex
	claims map[string]wsticket.Claim
}

func (f *fakeTickets) add(userID uuid.UUID, roomID *uuid.UUID) string {
	value := "t-" + uuid.NewString()
	f.mu.Lock()
	if f.claims == nil {
		f.claims = map[string]wsticket.Claim{}
	}
	f.claims[value] = wsticket.Claim{UserID: userID, RoomID: roomID}
	f.mu.Unlock()
	return value
}

func (f *fakeTickets) Redeem(_ context.Context, value string) (wsticket.Claim, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.claims[value]
	if !ok {
		return wsticket.Claim{}, wsticket.ErrNotFound
	}
	delete(f.claims, value)
	return c, nil
}

type fakeRooms struct {
	mu      sync.Mutex
	members map[uuid.UUID]map[uuid.UUID]bool
	msgs    map[uuid.UUID][]Message
}

func newFakeRooms() *fakeRooms {
	return &fakeRooms{members: map[uuid.UUID]map[uuid.UUID]bool{}, msgs: map[uuid.UUID][]Message{}}
}

func (f *fakeRooms) addMember(roomID, userID uuid.UUID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.members[roomID] == nil {
		f.members[roomID] = map[uuid.UUID]bool{}
	}
	f.members[roomID][userID] = true
}

func (f *fakeRooms) IsMember(_ context.Context, roomID, userID uuid.UUID) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.members[roomID][userID], nil
}

func (f *fakeRooms) SendMessage(_ context.Context, authorID, roomID uuid.UUID, kind, body string, clientID uuid.UUID) (Message, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.members[roomID][authorID] {
		return Message{}, ErrForbidden
	}
	if strings.TrimSpace(body) == "" {
		return Message{}, ErrInvalidMessage
	}
	for _, m := range f.msgs[roomID] {
		if clientID != uuid.Nil && m.ClientID == clientID {
			return m, nil
		}
	}
	if clientID == uuid.Nil {
		clientID = uuid.New()
	}
	m := Message{
		ID:        uuid.New(),
		RoomID:    roomID,
		Seq:       int64(len(f.msgs[roomID]) + 1),
		AuthorID:  authorID,
		Kind:      kind,
		Body:      body,
		ClientID:  clientID,
		CreatedAt: time.Now().UTC(),
	}
	f.msgs[roomID] = append(f.msgs[roomID], m)
	return m, nil
}

func (f *fakeRooms) ListMessages(_ context.Context, callerID, roomID uuid.UUID, afterSeq int64, limit int) ([]Message, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.members[roomID][callerID] {
		return nil, ErrForbidden
	}
	out := make([]Message, 0)
	for _, m := range f.msgs[roomID] {
		if m.Seq > afterSeq {
			out = append(out, m)
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

type memBus struct {
	mu   sync.Mutex
	next int
	subs map[string]map[int]func([]byte)
}

func newMemBus() *memBus {
	return &memBus{subs: map[string]map[int]func([]byte){}}
}

func (b *memBus) Publish(_ context.Context, ch string, payload []byte) error {
	b.mu.Lock()
	handlers := make([]func([]byte), 0, len(b.subs[ch]))
	for _, h := range b.subs[ch] {
		handlers = append(handlers, h)
	}
	b.mu.Unlock()
	for _, h := range handlers {
		h(payload)
	}
	return nil
}

func (b *memBus) Subscribe(_ context.Context, ch string, handler func([]byte)) (func(), error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.subs[ch] == nil {
		b.subs[ch] = map[int]func([]byte){}
	}
	id := b.next
	b.next++
	b.subs[ch][id] = handler
	return func() {
		b.mu.Lock()
		delete(b.subs[ch], id)
		b.mu.Unlock()
	}, nil
}

type memPresence struct {
	mu    sync.Mutex
	rooms map[uuid.UUID]map[uuid.UUID]bool
}

func newMemPresence() *memPresence {
	return &memPresence{rooms: map[uuid.UUID]map[uuid.UUID]bool{}}
}

func (p *memPresence) Join(_ context.Context, roomID, userID uuid.UUID) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.rooms[roomID] == nil {
		p.rooms[roomID] = map[uuid.UUID]bool{}
	}
	joined := !p.rooms[roomID][userID]
	p.rooms[roomID][userID] = true
	return joined, nil
}

func (p *memPresence) Leave(_ context.Context, roomID, userID uuid.UUID) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	left := p.rooms[roomID][userID]
	delete(p.rooms[roomID], userID)
	return left, nil
}

func (p *memPresence) Heartbeat(context.Context, uuid.UUID, uuid.UUID) error { return nil }

type testEnv struct {
	g       *Gateway
	srv     *httptest.Server
	tickets *fakeTickets
	rooms   *fakeRooms
	pres    *memPresence
	now     func() time.Time
}

func newTestEnv(t *testing.T, clock func() time.Time) *testEnv {
	t.Helper()
	tickets := &fakeTickets{}
	rooms := newFakeRooms()
	pres := newMemPresence()
	var now func() time.Time
	if clock == nil {
		now = func() time.Time { return time.Now().UTC() }
	} else {
		now = clock
	}
	g := NewGateway(Options{
		Rooms:              rooms,
		Tickets:            tickets,
		Bus:                newMemBus(),
		Presence:           pres,
		Clock:              now,
		InsecureSkipVerify: true,
	})
	srv := httptest.NewServer(g)
	env := &testEnv{g: g, srv: srv, tickets: tickets, rooms: rooms, pres: pres, now: now}
	t.Cleanup(func() {
		srv.Close()
	})
	return env
}

func (e *testEnv) dial(t *testing.T, ticket string) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(e.srv.URL, "http") + "/v1?ticket=" + ticket
	conn, resp, err := websocket.Dial(ctx, url, nil)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	return conn
}

func send(t *testing.T, conn *websocket.Conn, env Envelope) {
	t.Helper()
	b, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := conn.Write(ctx, websocket.MessageText, b); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func readEnvelope(t *testing.T, conn *websocket.Conn) Envelope {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var env Envelope
	if err := json.Unmarshal(data, &env); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return env
}

func readType(t *testing.T, conn *websocket.Conn, typ string) Envelope {
	t.Helper()
	for i := 0; i < 10; i++ {
		env := readEnvelope(t, conn)
		if env.T == typ {
			return env
		}
	}
	t.Fatalf("no %q frame received", typ)
	return Envelope{}
}

func TestTokenBucket(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	var b tokenBucket
	for i := 0; i < int(RateBurst); i++ {
		if !b.allow(now) {
			t.Fatalf("message %d denied within burst", i+1)
		}
	}
	if b.allow(now) {
		t.Fatal("message beyond burst must be denied")
	}
	if !b.allow(now.Add(100 * time.Millisecond)) {
		t.Fatal("one token must refill after 100ms")
	}
}

func TestHubSlowConsumer(t *testing.T) {
	h := newHub()
	slow := &client{send: make(chan Envelope, 1), resync: make(chan struct{}, 1)}
	fast := &client{send: make(chan Envelope, 4), resync: make(chan struct{}, 1)}
	slow.send <- Envelope{T: "filler"}
	join := func(c *client) {
		done := make(chan struct{})
		h.join <- joinReq{client: c, done: done}
		<-done
	}
	join(slow)
	join(fast)
	ev := Envelope{T: "event", Seq: 1, Ch: "room:x"}
	h.publish <- ev
	select {
	case got := <-fast.send:
		if got.Seq != 1 {
			t.Fatalf("fast consumer got %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("fast consumer did not receive event")
	}
	select {
	case <-slow.resync:
	case <-time.After(time.Second):
		t.Fatal("slow consumer was not marked for resync")
	}
	if len(slow.send) != 1 {
		t.Fatal("slow consumer queue must not grow")
	}
	// The slow consumer is removed from the hub; the next event reaches only
	// the fast consumer.
	h.publish <- Envelope{T: "event", Seq: 2, Ch: "room:x"}
	select {
	case got := <-fast.send:
		if got.Seq != 2 {
			t.Fatalf("fast consumer got %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("fast consumer did not receive second event")
	}
	h.stop <- struct{}{}
	<-h.done
}

func TestWebSocketFanoutPresenceAndReplay(t *testing.T) {
	env := newTestEnv(t, nil)
	roomID := uuid.New()
	user1, user2 := uuid.New(), uuid.New()
	env.rooms.addMember(roomID, user1)
	env.rooms.addMember(roomID, user2)

	// Seed a message so replay has something to send.
	clientID := uuid.New()
	if _, err := env.rooms.SendMessage(context.Background(), user2, roomID, "chat", "older", clientID); err != nil {
		t.Fatalf("seed message: %v", err)
	}

	c1 := env.dial(t, env.tickets.add(user1, nil))
	defer func() { _ = c1.CloseNow() }()
	send(t, c1, Envelope{T: "sub", Ch: RoomChannel(roomID), D: mustRaw(SubscribeData{LastSeq: ptr[int64](0)})})
	var pres, ev Envelope
	var gotPresence, gotEvent bool
	for !gotPresence || !gotEvent {
		frame := readEnvelope(t, c1)
		switch frame.T {
		case "presence":
			pres, gotPresence = frame, true
		case "event":
			ev, gotEvent = frame, true
		}
	}
	var pd PresenceData
	_ = json.Unmarshal(pres.D, &pd)
	if len(pd.Joined) != 1 || pd.Joined[0] != user1.String() {
		t.Fatalf("presence joined = %+v, want user1", pd)
	}
	if ev.Seq != 1 {
		t.Fatalf("replay seq = %d, want 1", ev.Seq)
	}

	c2 := env.dial(t, env.tickets.add(user2, &roomID))
	defer func() { _ = c2.CloseNow() }()
	// c2's room ticket auto-subscribes and broadcasts presence to the hub.
	_ = readType(t, c2, "presence")
	_ = readType(t, c1, "presence")

	// User1 sends a message; both clients receive the event.
	clientID2 := uuid.New()
	send(t, c1, Envelope{
		T:  "msg",
		Ch: RoomChannel(roomID),
		D:  mustRaw(MessageData{Kind: "chat", Body: "hi", ClientID: clientID2.String()}),
	})
	for _, conn := range []*websocket.Conn{c1, c2} {
		ev := readType(t, conn, "event")
		if ev.Seq != 2 {
			t.Fatalf("event seq = %d, want 2", ev.Seq)
		}
		var data EventMessage
		if err := json.Unmarshal(ev.D, &data); err != nil {
			t.Fatalf("event data: %v", err)
		}
		if data.Body != "hi" || data.ClientID != clientID2.String() {
			t.Fatalf("event data = %+v", data)
		}
	}
	// Duplicate client id returns the original message (no new seq).
	send(t, c1, Envelope{
		T:  "msg",
		Ch: RoomChannel(roomID),
		D:  mustRaw(MessageData{Kind: "chat", Body: "changed", ClientID: clientID2.String()}),
	})
	for _, conn := range []*websocket.Conn{c1, c2} {
		ev = readType(t, conn, "event")
		if ev.Seq != 2 {
			t.Fatalf("duplicate event seq = %d, want 2", ev.Seq)
		}
	}

	// Unsubscribing removes c1; a new message reaches only c2.
	send(t, c1, Envelope{T: "unsub", Ch: RoomChannel(roomID)})
	_ = readType(t, c2, "presence")
	send(t, c2, Envelope{
		T:  "msg",
		Ch: RoomChannel(roomID),
		D:  mustRaw(MessageData{Kind: "chat", Body: "later", ClientID: uuid.NewString()}),
	})
	ev = readType(t, c2, "event")
	if ev.Seq != 3 {
		t.Fatalf("event seq = %d, want 3", ev.Seq)
	}

	_ = c1.Close(websocket.StatusNormalClosure, "bye")
	_ = c2.Close(websocket.StatusNormalClosure, "bye")
	waitGateway(t, env.g)
}

func ptr[T any](v T) *T { return &v }

func waitGateway(t *testing.T, g *Gateway) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		g.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("gateway did not finish handlers")
	}
}

func TestWebSocketRateLimit(t *testing.T) {
	fixed := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	env := newTestEnv(t, func() time.Time { return fixed })
	user := uuid.New()
	conn := env.dial(t, env.tickets.add(user, nil))
	defer func() { _ = conn.CloseNow() }()
	for i := 0; i < int(RateBurst); i++ {
		send(t, conn, Envelope{T: "ping"})
	}
	send(t, conn, Envelope{T: "bogus"})
	errEnv := readType(t, conn, "error")
	var data ErrorData
	_ = json.Unmarshal(errEnv.D, &data)
	if data.Code != "rate_limited" {
		t.Fatalf("error code = %q, want rate_limited", data.Code)
	}
	_ = conn.Close(websocket.StatusNormalClosure, "bye")
	waitGateway(t, env.g)
}

func TestWebSocketTicketAuthRejectsBadTicket(t *testing.T) {
	env := newTestEnv(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(env.srv.URL, "http") + "/v1?ticket=nope"
	_, resp, err := websocket.Dial(ctx, url, nil)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err == nil {
		t.Fatal("dial with a bad ticket must fail")
	}
	if resp == nil || resp.StatusCode != 401 {
		t.Fatalf("status = %v, want 401", resp)
	}
}

func TestConnectionLimit(t *testing.T) {
	g := NewGateway(Options{})
	user := uuid.New()
	for i := 0; i < MaxConnsPerUser; i++ {
		if !g.reserve(user) {
			t.Fatalf("reserve %d failed", i+1)
		}
	}
	if g.reserve(user) {
		t.Fatal("reserve beyond limit must fail")
	}
	for i := 0; i < MaxConnsPerUser; i++ {
		g.unpend(user)
	}
	if !g.reserve(user) {
		t.Fatal("reserve after release must succeed")
	}
	g.unpend(user)
}

func TestDrainSendsReconnectAndCloses1012(t *testing.T) {
	env := newTestEnv(t, nil)
	user := uuid.New()
	conn := env.dial(t, env.tickets.add(user, nil))
	send(t, conn, Envelope{T: "ping"})
	env.g.Drain()
	reconnect := readType(t, conn, "reconnect")
	var rd ReconnectData
	if err := json.Unmarshal(reconnect.D, &rd); err != nil {
		t.Fatalf("reconnect data: %v", err)
	}
	if rd.DelayMs < 500 || rd.DelayMs > 2000 {
		t.Fatalf("delayMs = %d, want 500..2000", rd.DelayMs)
	}
	// The next read sees the server close frame with 1012.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, _, err := conn.Read(ctx)
	if err == nil {
		t.Fatal("expected close error")
	}
	if status := websocket.CloseStatus(err); status != websocket.StatusServiceRestart {
		t.Fatalf("close status = %v, want 1012 (err=%v)", status, err)
	}
	_ = conn.CloseNow()
	waitGateway(t, env.g)
}

func TestRoomTicketRequiresMembership(t *testing.T) {
	env := newTestEnv(t, nil)
	roomID := uuid.New()
	user := uuid.New() // not added to env.rooms
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(env.srv.URL, "http") + "/v1?ticket=" + env.tickets.add(user, &roomID)
	_, resp, err := websocket.Dial(ctx, url, nil)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err == nil {
		t.Fatal("dial for a non-member must fail")
	}
	if resp == nil || resp.StatusCode != 403 {
		t.Fatalf("status = %v, want 403", resp)
	}
}

func TestWebSocketRejectsSystemMessageKind(t *testing.T) {
	env := newTestEnv(t, nil)
	roomID, user := uuid.New(), uuid.New()
	env.rooms.addMember(roomID, user)
	conn := env.dial(t, env.tickets.add(user, &roomID))
	defer func() { _ = conn.CloseNow() }()
	send(t, conn, Envelope{
		T:  "msg",
		Ch: RoomChannel(roomID),
		D:  mustRaw(MessageData{Kind: "system", Body: "forged", ClientID: uuid.NewString()}),
	})
	errEnv := readType(t, conn, "error")
	var data ErrorData
	_ = json.Unmarshal(errEnv.D, &data)
	if data.Code != "invalid_message" {
		t.Fatalf("error code = %q, want invalid_message", data.Code)
	}
	_ = conn.Close(websocket.StatusNormalClosure, "bye")
	waitGateway(t, env.g)
}

func TestWebSocketEvictionStopsDelivery(t *testing.T) {
	env := newTestEnv(t, nil)
	roomID := uuid.New()
	host, member := uuid.New(), uuid.New()
	env.rooms.addMember(roomID, host)
	env.rooms.addMember(roomID, member)

	c1 := env.dial(t, env.tickets.add(host, &roomID))
	defer func() { _ = c1.CloseNow() }()
	_ = readType(t, c1, "presence")
	c2 := env.dial(t, env.tickets.add(member, &roomID))
	defer func() { _ = c2.CloseNow() }()
	_ = readType(t, c2, "presence")
	_ = readType(t, c1, "presence")

	payload, err := json.Marshal(EvictionEnvelope(roomID, &member))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := env.g.bus.Publish(context.Background(), RoomChannel(roomID), payload); err != nil {
		t.Fatalf("publish: %v", err)
	}

	var notice ErrorData
	if err := json.Unmarshal(readType(t, c2, "error").D, &notice); err != nil {
		t.Fatalf("error data: %v", err)
	}
	if notice.Code != "removed" {
		t.Fatalf("code = %q, want removed", notice.Code)
	}

	send(t, c1, Envelope{
		T:  "msg",
		Ch: RoomChannel(roomID),
		D:  mustRaw(MessageData{Kind: "chat", Body: "after", ClientID: uuid.NewString()}),
	})
	_ = readType(t, c1, "event")
	// The next thing the removed member hears is the answer to their own frame,
	// not the room's message.
	send(t, c2, Envelope{T: "nonsense"})
	if got := readEnvelope(t, c2); got.T != "error" {
		t.Fatalf("removed member received %q", got.T)
	}
}
