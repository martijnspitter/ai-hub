package cards

import "testing"

func TestTableTextAlignsTheColumns(t *testing.T) {
	data := `{"caption": "Slowest tests", "columns": ["Test", "Time", "Runs"],
	          "rows": [["TestRebuild", "4.2s", "3"], ["TestAsks", "12.9s", ""]]}`
	want := "Slowest tests\n" +
		"  Test         Time   Runs\n" +
		"  -----------  -----  ----\n" +
		"  TestRebuild  4.2s   3\n" +
		"  TestAsks     12.9s"
	if got := Text(card("table", data)); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if got := Text(card("table", `{"columns": ["A"], "rows": [["x"]]}`)); got != "A\n-\nx" {
		t.Fatalf("without a caption: %q", got)
	}
}

func TestInvalidTableCardsNameTheField(t *testing.T) {
	for name, tc := range map[string]struct{ data, field, code string }{
		"no rows":           {`{"columns": ["a"]}`, "/cards/0/data/rows", "required"},
		"too many columns":  {`{"columns": ["1","2","3","4","5","6","7","8","9"], "rows": [["x"]]}`, "/cards/0/data/columns", "too_many"},
		"a missing cell":    {`{"columns": ["a", "b"], "rows": [["x", "y"], ["x"]]}`, "/cards/0/data/rows/1", "wrong_cell_count"},
		"a number cell":     {`{"columns": ["a"], "rows": [[3]]}`, "/cards/0/data/rows/0/0", "wrong_type"},
		"empty column":      {`{"columns": [""], "rows": [["x"]]}`, "/cards/0/data/columns/0", "too_short"},
		"newline in a cell": {`{"columns": ["a"], "rows": [["x\ny"]]}`, "/cards/0/data/rows/0/0", "control_character"},
	} {
		t.Run(name, func(t *testing.T) {
			if f := fieldError(t, card("table", tc.data)); f.Field != tc.field || f.Code != tc.code {
				t.Fatalf("want %s at %s, got %+v", tc.code, tc.field, f)
			}
		})
	}
	// 51 rows.
	rows := `["x"]`
	for range 50 {
		rows += `, ["x"]`
	}
	if f := fieldError(t, card("table", `{"columns": ["a"], "rows": [`+rows+`]}`)); f.Field != "/cards/0/data/rows" || f.Code != "too_many" {
		t.Fatalf("51 rows: %+v", f)
	}
}
