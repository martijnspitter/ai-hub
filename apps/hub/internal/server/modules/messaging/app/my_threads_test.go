package app_test

import (
	"context"
	"testing"
	"time"
)

// A channel's threads for the sidebar (#553): the ones where my unit posted or was mentioned, by my unit's activity.
func TestListMyThreads(t *testing.T) {
	ctx := context.Background()
	svc, _, clock, _ := closeSetup(t)
	if _, err := svc.CreateChannel(ctx, actor("anna"), "k0", "dev", "", ""); err != nil {
		t.Fatal(err)
	}
	post := func(who, key, body string) string {
		t.Helper()
		m, err := svc.Post(ctx, actor(who), key, "dev", body, nil, "", "")
		if err != nil {
			t.Fatal(err)
		}
		return m.Message.ID
	}
	reply := func(who, key, thread, body string) {
		t.Helper()
		if _, err := svc.Reply(ctx, actor(who), key, thread, body, nil, "", ""); err != nil {
			t.Fatal(err)
		}
	}
	mine := func(who string, after string, limit int) ([]string, string) {
		t.Helper()
		views, next, err := svc.ListMyThreads(ctx, actor(who), "dev", after, limit)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, v := range views {
			out = append(out, v.Thread.ID)
		}
		return out, next
	}

	first := post("anna", "p1", "Anna's first")
	bobs := post("bob", "p2", "Bob's, no mention")
	second := post("anna/agent", "p3", "Anna's agent's")
	mentioned := post("bob", "p4", "Bob asks @anna to look")
	archived := post("anna", "p5", "Old one")
	// Bob's later activity never moves Anna's threads; Anna's reply does.
	reply("bob", "r1", first, "Bob replies later")
	reply("anna", "r2", second, "Anna replies")
	if _, err := svc.CloseThread(ctx, actor("anna"), "c1", archived, ""); err != nil {
		t.Fatal(err)
	}
	clock.advance(3 * 24 * time.Hour)
	if _, err := svc.ArchiveClosed(ctx, 48*time.Hour); err != nil {
		t.Fatal(err)
	}

	t.Run("the unit's threads, newest unit activity first, mentions included, archived left out", func(t *testing.T) {
		got, _ := mine("anna", "", 10)
		if !same(got, second, mentioned, first) {
			t.Fatalf("got %v, want %v", got, []string{second, mentioned, first})
		}
	})
	t.Run("a person and their agent see the same list", func(t *testing.T) {
		got, _ := mine("anna/agent", "", 10)
		if !same(got, second, mentioned, first) {
			t.Fatalf("got %v", got)
		}
	})
	t.Run("another person's activity never counts", func(t *testing.T) {
		got, _ := mine("bob", "", 10)
		if !same(got, first, mentioned, bobs) {
			t.Fatalf("bob: got %v, want %v", got, []string{first, mentioned, bobs})
		}
		carol, _ := mine("carol", "", 10)
		if len(carol) != 0 {
			t.Fatalf("carol has no activity: %v", carol)
		}
	})
	t.Run("limit and the cursor", func(t *testing.T) {
		got, next := mine("anna", "", 2)
		if !same(got, second, mentioned) || next == "" {
			t.Fatalf("page 1: %v %q", got, next)
		}
		got, next = mine("anna", next, 2)
		if !same(got, first) || next != "" {
			t.Fatalf("page 2: %v %q", got, next)
		}
	})
	t.Run("a direct conversation is not a channel", func(t *testing.T) {
		dm, _, err := svc.StartDirect(ctx, actor("anna"), "d1", []string{"bob"})
		if err != nil {
			t.Fatal(err)
		}
		_, _, real := svc.ListMyThreads(ctx, actor("carol"), dm.Space.ID, "", 5)
		_, _, fake := svc.ListMyThreads(ctx, actor("carol"), "spc_01unknownunknownunknown0000", "", 5)
		if real == nil || fake == nil || real.Error() != fake.Error() {
			t.Fatalf("real %v, unknown %v", real, fake)
		}
	})
}
