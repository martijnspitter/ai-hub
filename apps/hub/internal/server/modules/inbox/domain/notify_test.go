package domain

import (
	"errors"
	"reflect"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

func TestRecipientsHonourMuteAndFollow(t *testing.T) {
	muted := map[string]string{bob: ModeMuted}
	following := map[string]string{bob: ModeFollowing}
	cases := []struct {
		name string
		p    Posted
		want []Recipient
	}{
		{
			name: "a muted channel takes away replies",
			p:    Posted{AuthorID: anna, ThreadAuthors: []string{anna, bob}, SpaceModes: muted},
			want: nil,
		},
		{
			name: "a muted thread takes away replies",
			p:    Posted{AuthorID: anna, ThreadAuthors: []string{anna, bob}, ThreadModes: muted},
			want: nil,
		},
		{
			name: "a muted conversation takes away direct messages",
			p:    Posted{AuthorID: anna, Direct: true, Participants: []string{anna, bob}, ThreadAuthors: []string{anna}, SpaceModes: muted},
			want: nil,
		},
		{
			name: "a mention reaches a muted person",
			p:    Posted{AuthorID: anna, Mentions: []string{bob}, ThreadAuthors: []string{anna, bob}, SpaceModes: muted, ThreadModes: muted},
			want: []Recipient{{bob, KindMention}},
		},
		{
			name: "an ask reaches a muted person",
			p:    Posted{AuthorID: anna, Asked: []string{bob}, Mentions: []string{bob}, ThreadAuthors: []string{anna, bob}, SpaceModes: muted},
			want: []Recipient{{bob, KindAsk}},
		},
		{
			name: "following a channel: every message of every thread, whoever posted in it",
			p:    Posted{AuthorID: anna, ThreadAuthors: []string{anna}, SpaceModes: following},
			want: []Recipient{{bob, KindFollow}},
		},
		{
			name: "following a thread",
			p:    Posted{AuthorID: anna, ThreadAuthors: []string{anna}, ThreadModes: following},
			want: []Recipient{{bob, KindFollow}},
		},
		{
			name: "someone who posted in a followed thread gets a reply, once",
			p:    Posted{AuthorID: anna, ThreadAuthors: []string{anna, bob}, ThreadModes: following},
			want: []Recipient{{bob, KindReply}},
		},
		{
			name: "a thread's mute wins over its channel's follow",
			p:    Posted{AuthorID: anna, ThreadAuthors: []string{anna}, SpaceModes: following, ThreadModes: muted},
			want: nil,
		},
		{
			name: "a thread's follow wins over its channel's mute",
			p:    Posted{AuthorID: anna, ThreadAuthors: []string{anna}, SpaceModes: muted, ThreadModes: following},
			want: []Recipient{{bob, KindFollow}},
		},
		{
			name: "the author never follows their own message",
			p:    Posted{AuthorID: bob, ThreadAuthors: []string{bob}, SpaceModes: following},
			want: nil,
		},
		{
			name: "a deactivated follower gets nothing",
			p:    Posted{AuthorID: anna, ThreadAuthors: []string{anna}, SpaceModes: following, Deactivated: map[string]bool{bob: true}},
			want: nil,
		},
		{
			name: "a hub notice reaches no follower",
			p:    Posted{AuthorID: "system", Notice: true, SpaceModes: following},
			want: nil,
		},
		{
			name: "followers come in a stable order",
			p:    Posted{AuthorID: anna, SpaceModes: map[string]string{carol: ModeFollowing, bob: ModeFollowing}},
			want: []Recipient{{bob, KindFollow}, {carol, KindFollow}},
		},
		{
			name: "mute is the muter's own: others still get replies",
			p:    Posted{AuthorID: anna, ThreadAuthors: []string{anna, bob, carol}, SpaceModes: muted},
			want: []Recipient{{carol, KindReply}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Recipients(c.p); !reflect.DeepEqual(got, c.want) {
				t.Errorf("Recipients = %v, want %v", got, c.want)
			}
		})
	}
}

func TestSetModes(t *testing.T) {
	cases := []struct {
		name string
		got  func() ([]kernel.Event, error)
		want []kernel.Event
	}{
		{
			"mute a channel", func() ([]kernel.Event, error) { return SetSpaceMode(anna, "spc_1", ModeNormal, ModeMuted) },
			[]kernel.Event{SpaceNotifySet{ActorID: anna, SpaceID: "spc_1", Mode: ModeMuted}},
		},
		{
			"follow a muted thread", func() ([]kernel.Event, error) { return SetThreadMode(anna, "msg_1", ModeMuted, ModeFollowing) },
			[]kernel.Event{ThreadNotifySet{ActorID: anna, ThreadID: "msg_1", Mode: ModeFollowing}},
		},
		{"the mode already set records nothing", func() ([]kernel.Event, error) { return SetThreadMode(anna, "msg_1", ModeMuted, ModeMuted) }, nil},
	}
	for _, c := range cases {
		got, err := c.got()
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v %v, want %v", c.name, got, err, c.want)
		}
	}
	if _, err := SetSpaceMode(anna, "spc_1", ModeNormal, "loud"); !errors.Is(err, ErrInvalidMode) {
		t.Errorf("an unknown mode: %v", err)
	}
}
