package eval

import "testing"

func TestCompare(t *testing.T) {
	a := []Result{{Scenario: "z", Pass: true}, {Scenario: "a", Error: "offline"}}
	b := []Result{{Scenario: "a", Pass: true}, {Scenario: "z"}}
	c, err := Compare(a, b)
	if err != nil || len(c) != 2 || c[0].Before != "error" || c[0].After != "pass" || c[1].After != "fail" {
		t.Fatal(c, err)
	}
	for _, bad := range [][]Result{nil, {{}}, {a[0], a[0]}} {
		if _, err := Compare(a, bad); err == nil {
			t.Error(bad)
		}
	}
}

func TestCompareCoverage(t *testing.T) {
	c, err := Compare([]Result{{Scenario: "a"}}, []Result{{Scenario: "b"}})
	if err != nil || len(c) != 2 || c[0].After != "missing" || c[1].Before != "missing" {
		t.Fatal(c, err)
	}
}

func TestRegression(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		want     bool
	}{
		{"pass", "fail", true}, {"pass", "missing", true}, {"fail", "error", true}, {"error", "error", false}, {"missing", "fail", false}, {"fail", "pass", false},
	} {
		if (Change{Before: tc.from, After: tc.to}).Regression() != tc.want {
			t.Error(tc)
		}
	}
}
