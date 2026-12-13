package web

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

)

func TestTheOwnerSetsAndClearsACustomersNumber(t *testing.T) {
	st := testStore(t)
	s, ts := newTestServer(t, nil)
	s.Store = st
	s.LoginRequired = true
	x := twoShops(t, st)
	ctx := context.Background()
	mine, err := st.CreateCustomer(ctx, x.a.ID, "Ramesh", []string{})
	if err != nil {
		t.Fatal(err)
	}
	theirs, err := st.CreateCustomer(ctx, x.b.ID, "Suresh", []string{})
	if err != nil {
		t.Fatal(err)
	}
	owner := signIn(t, st, x.a.ID, x.aOwner.ID, "app")
	helper := signIn(t, st, x.a.ID, x.aHelper.ID, "app")
	other := signIn(t, st, x.b.ID, x.bOwner.ID, "app")
	path := func(shop, cust int64) string {
		return fmt.Sprintf("%s/api/shops/%d/customers/%d/phone", ts.URL, shop, cust)
	}
	put := func(url, phone, token string) (int, map[string]any) {
		t.Helper()
		resp, out := call(t, "PUT", url, `{"phone":"`+phone+`"}`, token, nil, "")
		return resp.StatusCode, out
	}
	stateOf := func(token string) string {
		t.Helper()
		resp, err := func() (*http.Response, error) {
			req, _ := http.NewRequest("GET", fmt.Sprintf("%s/api/shops/%d/state", ts.URL, x.a.ID), nil)
			req.Header.Set("Authorization", "Bearer "+token)
			return http.DefaultClient.Do(req)
		}()
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		return string(raw)
	}

	if code, out := put(path(x.a.ID, mine), "98000 00002", owner); code != http.StatusOK || out["phone"] != "…0002" {
		t.Fatalf("the owner saving a number: %d %v", code, out)
	}
	c, err := st.Customer(ctx, x.a.ID, mine)
	if err != nil || c.Phone != "919800000002" {
		t.Fatalf("saved %+v (%v)", c, err)
	}
	if body := stateOf(owner); strings.Contains(body, "9800000002") || !strings.Contains(body, `"phone":"…0002"`) ||
		!strings.Contains(body, "Number save kiya: Ramesh (…0002)") {
		t.Fatalf("state after saving: %.600s", body)
	}

	for _, c := range []struct {
		name, url, phone, token string
		code                    int
		errCode                 string
	}{
		{"a helper", path(x.a.ID, mine), "9800000003", helper, http.StatusForbidden, "owner_only"},
		{"another shop's owner", path(x.a.ID, mine), "9800000003", other, http.StatusForbidden, "not_your_shop"},
		{"another shop's customer", path(x.a.ID, theirs), "9800000003", owner, http.StatusNotFound, "no_customer"},
		{"another shop's customer from its own path", path(x.b.ID, theirs), "9800000003", owner, http.StatusForbidden, "not_your_shop"},
		{"no session", path(x.a.ID, mine), "9800000003", "", http.StatusUnauthorized, "login"},
		{"junk", path(x.a.ID, mine), "12345", owner, http.StatusBadRequest, "bad_phone"},
		{"not a mobile", path(x.a.ID, mine), "58000 00002", owner, http.StatusBadRequest, "bad_phone"},
		{"letters", path(x.a.ID, mine), "call me", owner, http.StatusBadRequest, "bad_phone"},
		{"the owner's own number", path(x.a.ID, mine), "98111 10001", owner, http.StatusConflict, "member_phone"},
		{"the helper's number", path(x.a.ID, mine), "+91 98333 30012", owner, http.StatusConflict, "member_phone"},
	} {
		if code, out := put(c.url, c.phone, c.token); code != c.code || out["error"] != c.errCode {
			t.Errorf("%s: %d %v, want %d %s", c.name, code, out, c.code, c.errCode)
		}
	}
	if c, _ := st.Customer(ctx, x.a.ID, mine); c.Phone != "919800000002" {
		t.Fatalf("a refused request changed the number to %q", c.Phone)
	}
	if c, _ := st.Customer(ctx, x.b.ID, theirs); c.Phone != "" {
		t.Fatalf("the other shop's customer got %q", c.Phone)
	}
	if resp, _ := call(t, "PUT", path(x.a.ID, mine), `{"phone":`, owner, nil, ""); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("broken JSON: %d", resp.StatusCode)
	}
	if resp, _ := call(t, "DELETE", path(x.a.ID, mine), "", helper, nil, ""); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("a helper clearing: %d", resp.StatusCode)
	}

	second, err := st.CreateCustomer(ctx, x.a.ID, "Ramesh Kumar", []string{})
	if err != nil {
		t.Fatal(err)
	}
	if code, out := put(path(x.a.ID, second), "9800000002", owner); code != http.StatusConflict || out["error"] != "phone_saved" || out["name"] != "Ramesh" {
		t.Fatalf("a number already saved for Ramesh: %d %v", code, out)
	}
	if resp, out := call(t, "PUT", path(x.a.ID, second), `{"phone":"9800000002","shared":true}`, owner, nil, ""); resp.StatusCode != http.StatusConflict || out["name"] != "Ramesh" {
		t.Fatalf("a number on another khata is never saved twice: %d %v", resp.StatusCode, out)
	}
	if c, _ := st.Customer(ctx, x.a.ID, second); c.Phone != "" {
		t.Fatalf("the second khata got %q", c.Phone)
	}
	if c, _ := st.Customer(ctx, x.a.ID, mine); !c.PhoneCheck {
		t.Fatal("a number from the app is not asked about before its first reminder")
	}

	if resp, out := call(t, "DELETE", path(x.a.ID, mine), "", owner, nil, ""); resp.StatusCode != http.StatusOK || out["phone"] != "" {
		t.Fatalf("clearing: %d %v", resp.StatusCode, out)
	}
	if c, _ := st.Customer(ctx, x.a.ID, mine); c.Phone != "" {
		t.Fatalf("after clearing: %q", c.Phone)
	}
	if body := stateOf(owner); !strings.Contains(body, "Number hataya: Ramesh") {
		t.Fatalf("state after clearing: %.600s", body)
	}
}

func TestTheOwnersAppListsKhatasWithoutANumber(t *testing.T) {
	st := testStore(t)
	s, ts := newTestServer(t, nil)
	s.Store = st
	s.LoginRequired = true
	x := twoShops(t, st)
	ctx := context.Background()
	ramesh, err := st.CreateCustomer(ctx, x.a.ID, "Ramesh", []string{"ramesh bhaiya"})
	if err != nil {
		t.Fatal(err)
	}
	pintu, err := st.CreateCustomer(ctx, x.a.ID, "Pintu", []string{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetCustomerPhone(ctx, x.a.ID, pintu, "919800000002", false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateCustomer(ctx, x.b.ID, "Suresh", []string{}); err != nil {
		t.Fatal(err)
	}
	owner := signIn(t, st, x.a.ID, x.aOwner.ID, "app")
	helper := signIn(t, st, x.a.ID, x.aHelper.ID, "app")
	other := signIn(t, st, x.b.ID, x.bOwner.ID, "app")
	url := fmt.Sprintf("%s/api/shops/%d/customers/no-phone", ts.URL, x.a.ID)

	resp, out := call(t, "GET", url, "", owner, nil, "")
	list, _ := out["customers"].([]any)
	if resp.StatusCode != http.StatusOK || len(list) != 1 {
		t.Fatalf("the owner's list: %d %v", resp.StatusCode, out)
	}
	got := list[0].(map[string]any)
	if got["id"] != float64(ramesh) || got["name"] != "Ramesh" || fmt.Sprint(got["aliases"]) != "[ramesh bhaiya]" || len(got) != 3 {
		t.Fatalf("listed %v", got)
	}
	for _, c := range []struct {
		name, token string
		code        int
	}{
		{"a helper", helper, http.StatusForbidden},
		{"another shop's owner", other, http.StatusForbidden},
		{"no session", "", http.StatusUnauthorized},
	} {
		if resp, out := call(t, "GET", url, "", c.token, nil, ""); resp.StatusCode != c.code || out["customers"] != nil {
			t.Errorf("%s: %d %v", c.name, resp.StatusCode, out)
		}
	}
}
