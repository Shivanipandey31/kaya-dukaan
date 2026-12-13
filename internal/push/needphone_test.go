package push

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

func TestNeedPhoneGoesSilentlyToTheOwnersPhonesWithOnlyIds(t *testing.T) {
	tokens := &fakeTokens{lang: map[int64]string{1: "hi"}, tokens: map[int64][]store.PushToken{1: {{ID: 1, Token: "owner-phone"}}}}
	s := &fakeSender{done: make(chan struct{}, 4)}
	p := New(s, tokens, quiet())
	running(t, p)
	if !p.NeedPhone(1, 42) {
		t.Fatal("not queued")
	}
	wait(t, s, 1)
	m := s.got[0]
	if m.Token != "owner-phone" || m.Title != "" || m.Body != "" || m.Channel != "" {
		t.Fatalf("a silent push has words or a channel: %+v", m)
	}
	want := map[string]string{"kind": "need_phone", "shop_id": "1", "customer_id": "42"}
	if len(m.Data) != len(want) {
		t.Fatalf("data %v, want %v", m.Data, want)
	}
	for k, v := range want {
		if m.Data[k] != v {
			t.Fatalf("data %v, want %v", m.Data, want)
		}
	}
	if !slices.Equal(tokens.asked, []bool{true}) {
		t.Fatalf("helpers' phones were asked too: %v", tokens.asked)
	}
	var none *Pusher
	if none.NeedPhone(1, 42) {
		t.Fatal("push turned off queued a need_phone")
	}
}

func TestASilentPushIsSentAsADataMessage(t *testing.T) {
	srv, got := fakeFCM(t, 200, `{}`)
	f := newFCM(srv.URL, srv.Client())
	if err := f.Send(context.Background(), message(job{shopID: 7, kind: NeedPhone, customer: 42}, "hi", "phone-token", "")); err != nil {
		t.Fatal(err)
	}
	gotJSON, _ := json.Marshal((*got)[0].body["message"])
	want := `{"android":{"priority":"high"},"data":{"customer_id":"42","kind":"need_phone","shop_id":"7"},"token":"phone-token"}`
	if string(gotJSON) != want {
		t.Fatalf("sent %s\nwant %s", gotJSON, want)
	}
}
