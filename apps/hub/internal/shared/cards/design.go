package cards

import (
	"encoding/json"
	"strconv"
	"strings"
)

// DesignV1 is the data of a design@1 card (schema DesignCardV1, ADR-0039): one to three designs, artifacts of kind
// `design` that a person looks at in the thread and opens full size. The card names them; it holds no content.
type DesignV1 struct {
	Artifacts []DesignV1Artifact `json:"artifacts"`
}

// DesignV1Artifact is one design of the card: the artifact's id and the name and rationale it was posted with.
type DesignV1Artifact struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Rationale string `json:"rationale,omitempty"`
}

// Limits of design@1, as in the schema.
const (
	designMaxArtifacts = 3
	designMaxID        = 100
	designMaxName      = 80
	designMaxRationale = 280
	designIDPrefix     = "art_"
)

// DesignKey is the catalog entry of the design card.
const DesignKey = "design@1"

func checkDesignV1(c *checker, data any) {
	obj, ok := c.object(data, []string{"artifacts"})
	if !ok {
		return
	}
	v, ok := obj["artifacts"]
	if !ok {
		return
	}
	c.at("artifacts", func(c *checker) {
		list, ok := c.array(v, 1, designMaxArtifacts)
		if !ok {
			return
		}
		seen := map[string]bool{}
		for i, item := range list {
			c.at(strconv.Itoa(i), func(c *checker) { checkDesignV1Artifact(c, item, seen) })
		}
	})
}

func checkDesignV1Artifact(c *checker, v any, seen map[string]bool) {
	obj, ok := c.object(v, []string{"id", "name"}, "rationale")
	if !ok {
		return
	}
	if id, ok := obj["id"]; ok {
		c.at("id", func(c *checker) {
			s, ok := c.text(id, 1, designMaxID)
			switch {
			case !ok:
			case !strings.HasPrefix(s, designIDPrefix) || len(s) == len(designIDPrefix):
				c.fail("invalid_id", "must be an artifact id (art_…)")
			case seen[s]:
				c.fail("duplicate", "is named twice in the card")
			default:
				seen[s] = true
			}
		})
	}
	if name, ok := obj["name"]; ok {
		c.at("name", func(c *checker) { c.text(name, 1, designMaxName) })
	}
	if rationale, ok := obj["rationale"]; ok {
		c.at("rationale", func(c *checker) { c.text(rationale, 1, designMaxRationale) })
	}
}

// designV1Text renders one block per design: its name and id, and the rationale under it:
//
//	Design 1/2: A · Roomy (art_01jd7k6n9fexbr5q2w8y3zt4ha)
//	  Large rows, one filter bar.
//	Design 2/2: B · Compact (art_01jd7k6n9fexbr5q2w8y3zt4hb)
func designV1Text(data []byte) (string, error) {
	var d DesignV1
	if err := json.Unmarshal(data, &d); err != nil {
		return "", err
	}
	var lines []string
	for i, a := range d.Artifacts {
		lines = append(lines, "Design "+strconv.Itoa(i+1)+"/"+strconv.Itoa(len(d.Artifacts))+": "+a.Name+" ("+a.ID+")")
		if a.Rationale != "" {
			lines = append(lines, "  "+a.Rationale)
		}
	}
	return strings.Join(lines, "\n"), nil
}

// ArtifactIDs lists the artifacts that the design@1 cards among cs name, in order (a card whose data doesn't decode names
// none; Validate has refused such a card before). The messaging write path asks the artifacts module about them.
func ArtifactIDs(cs []Card) []string {
	var ids []string
	for _, c := range cs {
		if c.Key() != DesignKey {
			continue
		}
		var d DesignV1
		if json.Unmarshal(c.Data, &d) != nil {
			continue
		}
		for _, a := range d.Artifacts {
			ids = append(ids, a.ID)
		}
	}
	return ids
}
