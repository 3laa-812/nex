//go:build integration

package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"

	roomspg "github.com/3laa-812/nex/backend/internal/modules/rooms/adapters/postgres"
	roomsapp "github.com/3laa-812/nex/backend/internal/modules/rooms/app"
	roomsdomain "github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
	"github.com/3laa-812/nex/backend/internal/platform/clock"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
	"github.com/3laa-812/nex/backend/internal/platform/wsgateway"
	"github.com/3laa-812/nex/backend/internal/platform/wsticket"
)

type integrationTickets struct{ issuer *wsticket.Issuer }

func (t integrationTickets) IssueRoomTicket(ctx context.Context, userID, roomID uuid.UUID) (string, time.Time, error) {
	room := roomID
	ticket, err := t.issuer.Issue(ctx, wsticket.Claim{UserID: userID, RoomID: &room})
	if err != nil {
		return "", time.Time{}, err
	}
	return ticket.Value, ticket.ExpiresAt, nil
}

// TestGatewayWithRedisAndPostgres exercises two gateway nodes on real Redis
// and Postgres: room-ticket connect, fan-out across nodes, presence TTL and
// drain with reconnect.
func TestGatewayWithRedisAndPostgres(t *testing.T) {
	pool := testkit.NewPostgres(t)
	rdb := testkit.NewRedis(t)
	store := roomspg.NewStore(pool)
	issuer := wsticket.NewIssuer(wsticket.NewRedisStore(rdb), clock.System{})
	svc := roomsapp.NewService(roomsapp.Deps{
		Tx:      db.NewRunner(pool),
		Repo:    store,
		Tickets: integrationTickets{issuer: issuer},
	})
	ctx := context.Background()

	owner := uuid.New()
	room, err := svc.CreateRoom(ctx, owner, roomsdomain.CreateInput{
		Kind:     roomsdomain.KindStudy,
		Title:    "Realtime room",
		Capacity: 5,
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	userA, userB := uuid.New(), uuid.New()
	joinA, err := svc.JoinRoom(ctx, userA, room.ID, "")
	if err != nil || joinA.WSTicket == "" {
		t.Fatalf("join A: %v ticket=%q", err, joinA.WSTicket)
	}
	joinB, err := svc.JoinRoom(ctx, userB, room.ID, "")
	if err != nil || joinB.WSTicket == "" {
		t.Fatalf("join B: %v ticket=%q", err, joinB.WSTicket)
	}

	newNode := func() (*wsgateway.Gateway, *httptest.Server) {
		nodeIssuer := wsticket.NewIssuer(wsticket.NewRedisStore(rdb), clock.System{})
		g := wsgateway.NewGateway(wsgateway.Options{
			Rooms:              roomPort{svc: svc},
			Tickets:            nodeIssuer,
			Bus:                wsgateway.NewRedisBus(rdb),
			Presence:           wsgateway.NewRedisPresence(rdb),
			InsecureSkipVerify: true,
		})
		return g, httptest.NewServer(g)
	}
	node1, srv1 := newNode()
	node2, srv2 := newNode()
	t.Cleanup(func() {
		srv1.Close()
		srv2.Close()
	})

	dial := func(srv *httptest.Server, ticket, ticketLabel string) *websocket.Conn {
		t.Helper()
		dctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/v1?ticket=" + ticket
		conn, resp, err := websocket.Dial(dctx, url, nil)
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		if err != nil {
			t.Fatalf("dial %s: %v", ticketLabel, err)
		}
		return conn
	}
	writeEnv := func(conn *websocket.Conn, env wsgateway.Envelope) {
		t.Helper()
		raw, err := json.Marshal(env)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		wctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := conn.Write(wctx, websocket.MessageText, raw); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	readEnv := func(conn *websocket.Conn) wsgateway.Envelope {
		t.Helper()
		rctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, data, err := conn.Read(rctx)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		var env wsgateway.Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		return env
	}
	// waitPresence waits for a presence frame that joins wantUser.
	waitPresence := func(conn *websocket.Conn, wantUser uuid.UUID) {
		t.Helper()
		for i := 0; i < 10; i++ {
			env := readEnv(conn)
			if env.T != "presence" {
				continue
			}
			var data wsgateway.PresenceData
			if err := json.Unmarshal(env.D, &data); err != nil {
				t.Fatalf("presence payload: %v", err)
			}
			for _, id := range data.Joined {
				if id == wantUser.String() {
					return
				}
			}
		}
		t.Fatalf("no presence join for %s", wantUser)
	}

	// A connects to node 1 with its room ticket.
	connA := dial(srv1, joinA.WSTicket, "A")
	defer func() { _ = connA.CloseNow() }()
	// Wait for A's own join first. The dial returns before the server has
	// published it, and B's join could otherwise arrive ahead of it and be
	// skipped while looking for A's.
	waitPresence(connA, userA)
	// The ticket is single use: a second node cannot redeem it.
	badCtx, badCancel := context.WithTimeout(context.Background(), 2*time.Second)
	_, badResp, badErr := websocket.Dial(badCtx,
		"ws"+strings.TrimPrefix(srv2.URL, "http")+"/v1?ticket="+joinA.WSTicket, nil)
	badCancel()
	if badResp != nil && badResp.Body != nil {
		_ = badResp.Body.Close()
	}
	if badErr == nil {
		t.Fatal("reusing a room ticket must fail")
	}

	// B connects to node 2 with its own room ticket.
	connB := dial(srv2, joinB.WSTicket, "B")
	defer func() { _ = connB.CloseNow() }()

	// B's join presence reaches A through Redis pub/sub and node 1's hub.
	waitPresence(connA, userB)
	waitPresence(connB, userB)

	// A sends a message. It is stored in Postgres and fanned out to B on the
	// other node through Redis.
	body := "hello across nodes"
	writeEnv(connA, wsgateway.Envelope{
		T:  "msg",
		Ch: wsgateway.RoomChannel(room.ID),
		D: mustJSON(t, wsgateway.MessageData{
			Kind:     "chat",
			Body:     body,
			ClientID: uuid.NewString(),
		}),
	})
	for _, conn := range []*websocket.Conn{connA, connB} {
		got := false
		for i := 0; i < 10 && !got; i++ {
			env := readEnv(conn)
			if env.T != "event" {
				continue
			}
			var data wsgateway.EventMessage
			if err := json.Unmarshal(env.D, &data); err != nil {
				t.Fatalf("event payload: %v", err)
			}
			if data.Body == body && data.Seq == 1 {
				got = true
			}
		}
		if !got {
			t.Fatal("message event was not delivered across nodes")
		}
	}
	var rows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM rooms.messages WHERE room_id = $1 AND body = $2`,
		room.ID, body).Scan(&rows); err != nil {
		t.Fatalf("count messages: %v", err)
	}
	if rows != 1 {
		t.Fatalf("stored messages = %d, want 1", rows)
	}

	// Presence has the contract TTL in Redis.
	key := "ws:presence:" + room.ID.String()
	ttl, err := rdb.PTTL(ctx, key).Result()
	if err != nil {
		t.Fatalf("presence ptll: %v", err)
	}
	if ttl <= 0 || ttl > 2*wsgateway.PresenceTTL {
		t.Fatalf("presence pttl = %s, want (0, 2m]", ttl)
	}
	score, err := rdb.ZScore(ctx, key, userA.String()).Result()
	if err != nil {
		t.Fatalf("presence score: %v", err)
	}
	nowMs := float64(time.Now().UTC().UnixMilli())
	if score <= nowMs || score > nowMs+float64((wsgateway.PresenceTTL+5*time.Second)/time.Millisecond) {
		t.Fatalf("presence score = %v, want within the TTL window", score)
	}

	// Presence expires after its TTL; an expired member counts as joined again.
	shortPresence := wsgateway.NewRedisPresenceWithTTL(rdb, 150*time.Millisecond, nil)
	expRoom := uuid.New()
	expUser := uuid.New()
	first, err := shortPresence.Join(ctx, expRoom, expUser)
	if err != nil || !first {
		t.Fatalf("short join: %v joined=%v", err, first)
	}
	time.Sleep(250 * time.Millisecond)
	again, err := shortPresence.Join(ctx, expRoom, expUser)
	if err != nil || !again {
		t.Fatalf("join after TTL: %v joined=%v, want true", err, again)
	}

	// Drain node 1: A gets reconnect with a jittered delay, then close 1012.
	node1.Drain()
	reconnect := readEnv(connA)
	if reconnect.T != "reconnect" {
		t.Fatalf("drain frame = %q, want reconnect", reconnect.T)
	}
	var rd wsgateway.ReconnectData
	if err := json.Unmarshal(reconnect.D, &rd); err != nil {
		t.Fatalf("reconnect payload: %v", err)
	}
	if rd.DelayMs < 500 || rd.DelayMs > 2000 {
		t.Fatalf("delayMs = %d, want 500..2000", rd.DelayMs)
	}
	rctx, rcancel := context.WithTimeout(context.Background(), 3*time.Second)
	_, _, err = connA.Read(rctx)
	rcancel()
	if status := websocket.CloseStatus(err); status != websocket.StatusServiceRestart {
		t.Fatalf("close status = %v, want 1012 (err=%v)", status, err)
	}
	_ = connA.CloseNow()
	_ = connB.Close(websocket.StatusNormalClosure, "bye")
	waitGateway(t, node1)
	waitGateway(t, node2)
}

func mustJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return raw
}

func waitGateway(t *testing.T, g *wsgateway.Gateway) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		g.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("gateway did not finish handlers")
	}
}
