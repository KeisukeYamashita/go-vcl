package vcl_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/KeisukeYamashita/go-vcl/vcl"
)

type acl struct {
	Name     string   `vcl:",label"`
	Entries  []string `vcl:",flat"`
	Comments []string `vcl:",comment"`
}

type probe struct {
	URL       string `vcl:".url"`
	Interval  string `vcl:".interval"`
	Threshold uint8  `vcl:".threshold"`
}

type backend struct {
	Name  string  `vcl:",label"`
	Host  string  `vcl:".host"`
	Port  *string `vcl:".port"`
	Probe *probe  `vcl:".probe,block"`
}

type sub struct {
	Name string `vcl:",label"`
	Body string `vcl:",body"`
}

type config struct {
	ACLs     []acl      `vcl:"acl,block"`
	Backends []*backend `vcl:"backend,block"`
	Subs     []sub      `vcl:"sub,block"`
	Comments []string   `vcl:",comment"`
	Untagged string
}

const recv = `
	#FASTLY recv
	if (req.method == "GET" && req.url !~ "^/admin") {
		set req.http.X-Route = table.lookup(routes, req.url, "default");
	} else if (client.ip ~ office || !req.http.Host) {
		call check_access;
	} else {
		return (synth(403, "Access denied"));
	}
	return (hash);
`

const mixed = `vcl 4.1;
import std;
include "external.vcl";
/* a " and a } are fine here */
acl office {
	"192.0.2.0"/24; # network
	! "192.0.2.10";
	"2001:db8::1";
}
backend origin {
	.host = "example.org";
	.port = "443";
	.probe = {
		.url = "/health;a=b";
		.interval = 1.5s;
		.threshold = 3;
	};
}
backend default none;
table routes {
	"/old": "https://example.org/new;a=b",
	".hidden": "hidden",
}
sub vcl_recv {` + recv + `}
`

func TestDecodeDeclarations(t *testing.T) {
	got := config{Untagged: "keep"}
	if errs := vcl.Decode([]byte(mixed), &got); len(errs) != 0 {
		t.Fatal(errs)
	}
	port := "443"
	want := config{
		ACLs: []acl{{"office", []string{`"192.0.2.0"/24`, `!"192.0.2.10"`, "2001:db8::1"}, []string{"network"}}},
		Backends: []*backend{
			{Name: "origin", Host: "example.org", Port: &port, Probe: &probe{"/health;a=b", "1.5s", 3}},
			{Name: "default"},
		},
		Subs:     []sub{{"vcl_recv", recv}},
		Comments: []string{`a " and a } are fine here`},
		Untagged: "keep",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestDecodeMap(t *testing.T) {
	var got map[string]any
	if errs := vcl.Decode([]byte(mixed), &got); len(errs) != 0 {
		t.Fatal(errs)
	}
	want := map[string]any{
		"acl": map[string]any{"office": []any{`"192.0.2.0"/24`, `!"192.0.2.10"`, "2001:db8::1"}},
		"backend": map[string]any{
			"origin": map[string]any{
				"host": "example.org", "port": "443",
				"probe": map[string]any{"url": "/health;a=b", "interval": "1.5s", "threshold": int64(3)},
			},
			"default": map[string]any{"none": map[string]any{}},
		},
		"table": map[string]any{"routes": map[string]any{"/old": "https://example.org/new;a=b", ".hidden": "hidden"}},
		"sub":   map[string]any{"vcl_recv": recv},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestDecodeNestedValues(t *testing.T) {
	input := `director pool random {
		.quorum = 50%;
		{ .backend = origin; .weight = 2; }
		{ .backend = backup; .weight = 1; }
	}
	table flags BOOL { "a": true, "b": false }
	table pages { "/": {html"<p>"hello"</p>"html} }
	probe status { .request = "GET / HTTP/1.1" "Host: example.org"; }
	weight = 1.5;`
	var got map[string]any
	if errs := vcl.Decode([]byte(input), &got); len(errs) != 0 {
		t.Fatal(errs)
	}
	want := map[string]any{
		"director": map[string]any{"pool": map[string]any{"random": map[string]any{
			"quorum": "50%", "": []any{
				map[string]any{"backend": "origin", "weight": int64(2)},
				map[string]any{"backend": "backup", "weight": int64(1)},
			},
		}}},
		"table": map[string]any{
			"flags": map[string]any{"BOOL": map[string]any{"a": true, "b": false}},
			"pages": map[string]any{"/": `<p>"hello"</p>`},
		},
		"probe":  map[string]any{"status": map[string]any{"request": "GET / HTTP/1.1\r\nHost: example.org"}},
		"weight": 1.5,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestDecodeMalformed(t *testing.T) {
	for _, input := range []string{
		"acl", "acl x", "acl {", "acl x {", "acl x;", "}", "/*", `"`, "sub { if (", "sub x { if ( }",
		"backend b { .host = ; }", "backend b { .host = }", "backend b { .host = ",
		"backend b { .host; }", "table t { key = 1; }", `table t { "k": { x = 1; } }`,
		`backend b { .host = "x; }`, "table t { \"k\": , }", "x = 1 + 2;", "x = 1 + ;",
		"sub x { set req.http.X = ; }", "acl a {}\x00", `x = {"unterminated`,
		strings.Repeat("!", 1000) + "true", strings.Repeat("{", 1000),
	} {
		got := map[string]any{"old": true}
		errs := vcl.Decode([]byte(input), &got)
		if len(errs) == 0 || !strings.HasPrefix(errs[0].Error(), "vcl:") {
			t.Errorf("Decode(%.64q) returned %v", input, errs)
		}
		if !reflect.DeepEqual(got, map[string]any{"old": true}) {
			t.Errorf("Decode(%.64q) changed the destination", input)
		}
	}
	var dst config
	errs := vcl.Decode([]byte("backend b {\n  .host = ;\n}"), &dst)
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "vcl:2:11:") {
		t.Fatalf("wrong syntax error location: %v", errs)
	}
}

func TestDecodeFieldErrors(t *testing.T) {
	got := config{Backends: []*backend{{Name: "keep"}}}
	input := `backend b { .host = 1; .probe = { .threshold = 256; }; }`
	errs := vcl.Decode([]byte(input), &got)
	if len(errs) != 2 || !strings.Contains(errs[0].Error(), "Backends[0].Host") || !strings.Contains(errs[1].Error(), "Backends[0].Probe.Threshold") {
		t.Fatalf("expected two field errors, got %v", errs)
	}
	if !reflect.DeepEqual(got, config{Backends: []*backend{{Name: "keep"}}}) {
		t.Fatalf("overwrote destination: %+v", got)
	}
}

func TestDecodeInvalidDestination(t *testing.T) {
	for _, dst := range []any{
		nil, (*config)(nil), config{}, new(int), new(map[int]any), new(map[string]string),
		&struct {
			X int `vcl:"x,bad"`
		}{},
		&struct {
			X string `vcl:"acl,block"`
		}{},
		&struct {
			X string `vcl:",flat"`
		}{},
		&struct {
			X *acl `vcl:"acl,block"`
		}{},
		&struct {
			X []int `vcl:",comment"`
		}{},
	} {
		if errs := vcl.Decode([]byte("# hi\nacl a {} acl b {}"), dst); len(errs) == 0 {
			t.Errorf("accepted %T", dst)
		}
	}
}

func TestDecodeEmpty(t *testing.T) {
	var m map[string]any
	if errs := vcl.Decode(nil, &m); len(errs) > 0 || m == nil || len(m) != 0 {
		t.Fatalf("empty map: %v, %v", m, errs)
	}
	var dst struct {
		Backend  *backend `vcl:"backend,block"`
		Comments []string `vcl:",comment"`
	}
	if errs := vcl.Decode([]byte("#\n//\n#no space\n//"), &dst); len(errs) > 0 {
		t.Fatal(errs)
	}
	if dst.Backend != nil || !reflect.DeepEqual(dst.Comments, []string{"", "", "no space", ""}) {
		t.Fatalf("got %+v", dst)
	}
}

func TestDecodeBodyAndCommentScope(t *testing.T) {
	const source = "acl /* header */ local { // inside\n\"localhost\"; } # end\n"
	var got struct {
		Source   string   `vcl:",body"`
		ACL      acl      `vcl:"acl,block"`
		Comments []string `vcl:",comment"`
	}
	if errs := vcl.Decode([]byte(source), &got); len(errs) > 0 {
		t.Fatal(errs)
	}
	if got.Source != source || !reflect.DeepEqual(got.Comments, []string{"header", "end"}) || !reflect.DeepEqual(got.ACL.Comments, []string{"inside"}) {
		t.Fatalf("got %+v", got)
	}
}

func FuzzDecode(f *testing.F) {
	for _, seed := range []string{mixed, "", "acl", "backend b { .host = ; }", "backend default none;", "/*", `"`, "#\n", "acl x { 1; }", "sub { if (", "x = 1 + 2;"} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		dst := config{Comments: []string{"keep"}}
		if errs := vcl.Decode(input, &dst); len(errs) > 0 && !reflect.DeepEqual(dst, config{Comments: []string{"keep"}}) {
			t.Fatal("modified struct on error")
		}
		m := map[string]any{"keep": true}
		if errs := vcl.Decode(input, &m); len(errs) > 0 && !reflect.DeepEqual(m, map[string]any{"keep": true}) {
			t.Fatal("modified map on error")
		}
	})
}

func TestDecodeSubroutines(t *testing.T) {
	const body = ` if (req.url == var.path) { return true; } return false; `
	const caller = ` if (matches("/")) { call route("home"); } elsif (req.method != "GET") { return (pass); } `
	input := `sub matches(STRING var.path) BOOL {` + body + `} sub vcl_recv {` + caller + `} acl later{"localhost";}`
	var got config
	if errs := vcl.Decode([]byte(input), &got); len(errs) > 0 {
		t.Fatal(errs)
	}
	if !reflect.DeepEqual(got.Subs, []sub{{"matches", body}, {"vcl_recv", caller}}) || len(got.ACLs) != 1 || got.ACLs[0].Name != "later" {
		t.Fatalf("got %+v", got)
	}
}

func TestDecodeScalars(t *testing.T) {
	type name string
	type enabled bool
	var got struct {
		Name    name    `vcl:"name"`
		Enabled enabled `vcl:"enabled"`
		Count   int16   `vcl:"count"`
		Weight  float32 `vcl:"weight"`
		Dynamic any     `vcl:"dynamic"`
		Ignored string  `vcl:"-"`
	}
	got.Ignored = "unchanged"
	input := `name = "a/b"; enabled = true; count = -123; weight = -1.5; dynamic = 10;`
	if errs := vcl.Decode([]byte(input), &got); len(errs) > 0 {
		t.Fatal(errs)
	}
	if got.Name != "a/b" || !got.Enabled || got.Count != -123 || got.Weight != -1.5 || got.Dynamic != int64(10) || got.Ignored != "unchanged" {
		t.Fatalf("got %+v", got)
	}
}

func TestDecodeMapConflicts(t *testing.T) {
	for _, input := range []string{"acl a {} acl a {}", "x = 1; .x = 2;", "x = 1; x = { a = 2; };"} {
		m := map[string]any{"old": true}
		if errs := vcl.Decode([]byte(input), &m); len(errs) == 0 || !reflect.DeepEqual(m, map[string]any{"old": true}) {
			t.Fatalf("Decode(%q) got %v and %v", input, m, errs)
		}
	}
}
