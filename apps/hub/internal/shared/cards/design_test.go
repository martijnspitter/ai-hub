package cards

import (
	"slices"
	"strings"
	"testing"
)

const designOK = `{"artifacts":[{"id":"art_01jd7k6n9fexbr5q2w8y3zt4ha","name":"A · Roomy","rationale":"Large rows."},{"id":"art_01jd7k6n9fexbr5q2w8y3zt4hb","name":"B · Compact"}]}`

func TestDesignCardIsValidAndHasATextVersion(t *testing.T) {
	got, err := Validate([]Card{card("design", designOK)})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Key() != DesignKey || HubOnly(DesignKey) {
		t.Fatalf("design@1 is a card clients send: %+v", got)
	}
	want := "Design 1/2: A · Roomy (art_01jd7k6n9fexbr5q2w8y3zt4ha)\n  Large rows.\nDesign 2/2: B · Compact (art_01jd7k6n9fexbr5q2w8y3zt4hb)"
	if text := Text(got[0]); text != want {
		t.Fatalf("text version:\n%s\nwant:\n%s", text, want)
	}
}

func TestInvalidDesignCardsNameTheField(t *testing.T) {
	id := `"art_01jd7k6n9fexbr5q2w8y3zt4ha"`
	for name, tc := range map[string]struct{ data, field, code string }{
		"no artifacts":   {`{}`, "/cards/0/data/artifacts", "required"},
		"empty":          {`{"artifacts":[]}`, "/cards/0/data/artifacts", "too_few"},
		"four":           {`{"artifacts":[` + strings.Repeat(`{"id":"art_1","name":"x"},`, 3) + `{"id":"art_2","name":"x"}]}`, "/cards/0/data/artifacts", "too_many"},
		"no name":        {`{"artifacts":[{"id":` + id + `}]}`, "/cards/0/data/artifacts/0/name", "required"},
		"not an art id":  {`{"artifacts":[{"id":"msg_1","name":"x"}]}`, "/cards/0/data/artifacts/0/id", "invalid_id"},
		"bare prefix":    {`{"artifacts":[{"id":"art_","name":"x"}]}`, "/cards/0/data/artifacts/0/id", "invalid_id"},
		"twice":          {`{"artifacts":[{"id":` + id + `,"name":"x"},{"id":` + id + `,"name":"y"}]}`, "/cards/0/data/artifacts/1/id", "duplicate"},
		"name too long":  {`{"artifacts":[{"id":` + id + `,"name":"` + strings.Repeat("n", 81) + `"}]}`, "/cards/0/data/artifacts/0/name", "too_long"},
		"rationale long": {`{"artifacts":[{"id":` + id + `,"name":"x","rationale":"` + strings.Repeat("r", 281) + `"}]}`, "/cards/0/data/artifacts/0/rationale", "too_long"},
		"escape in name": {`{"artifacts":[{"id":` + id + `,"name":"a\u001b[31m"}]}`, "/cards/0/data/artifacts/0/name", "control_character"},
		"unknown field":  {`{"artifacts":[{"id":` + id + `,"name":"x","html":"<b>"}]}`, "/cards/0/data/artifacts/0/html", "unknown_field"},
	} {
		t.Run(name, func(t *testing.T) {
			f := fieldError(t, card("design", tc.data))
			if f.Field != tc.field || f.Code != tc.code {
				t.Fatalf("want %s at %s, got %+v", tc.code, tc.field, f)
			}
		})
	}
}

func TestArtifactRefsListsWhatDesignAndDiffCardsName(t *testing.T) {
	cs := []Card{card("facts", `{"rows":[{"label":"a","value":"b"}]}`), card("design", designOK), card("diff", diffOK)}
	want := []ArtifactRef{
		{ID: "art_01jd7k6n9fexbr5q2w8y3zt4ha", Kind: "design"},
		{ID: "art_01jd7k6n9fexbr5q2w8y3zt4hb", Kind: "design"},
		{ID: "art_01jd7k6n9fexbr5q2w8y3zt4hc", Kind: "diff"},
	}
	if got := ArtifactRefs(cs); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := ArtifactRefs(nil); len(got) != 0 {
		t.Fatalf("no cards name no artifacts, got %v", got)
	}
}
