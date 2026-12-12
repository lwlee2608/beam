package ports

import (
	"reflect"
	"testing"
)

func TestParseListening(t *testing.T) {
	out := []byte(`LISTEN 0      4096       0.0.0.0:3000      0.0.0.0:*
LISTEN 0      4096          [::]:3000         [::]:*
LISTEN 0      128        0.0.0.0:22        0.0.0.0:*
LISTEN 0      511          [::1]:5173         [::]:*
LISTEN 0      4096 127.0.0.53%lo:53        0.0.0.0:*
LISTEN 0      4096             *:8080            *:*
LISTEN 0      4096 100.126.241.109%tailscale0:53585 0.0.0.0:*
LISTEN 0      4096    172.17.0.1:9000      0.0.0.0:*
LISTEN 0      4096     127.0.0.2:9100      0.0.0.0:*
LISTEN 0      4096     127.0.0.1:9200      0.0.0.0:*
LISTEN 0      4096 [::ffff:127.0.0.1]:9400      *:*
LISTEN 0      4096 [::ffff:0.0.0.0]:9500      *:*
LISTEN 0      4096 [::ffff:10.0.0.5]:9600      *:*
LISTEN 0      4096          9300      0.0.0.0:*
garbage
`)
	got := ParseListening(out, 1024)
	want := map[int]bool{3000: true, 5173: true, 8080: true, 9200: true, 9400: true, 9500: true}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestParseListeningNetstat(t *testing.T) {
	out := []byte(`Active Internet connections (including servers)
Proto Recv-Q Send-Q  Local Address          Foreign Address        (state)
tcp4       0     72  100.87.106.37.22       100.126.241.109.55790  ESTABLISHED
tcp4       0      0  127.0.0.1.3000         127.0.0.1.50000        ESTABLISHED
tcp4       0      0  127.0.0.1.64201        *.*                    LISTEN
tcp46      0      0  *.8092                 *.*                    LISTEN
tcp6       0      0  ::1.5199               *.*                    LISTEN
tcp4       0      0  *.22                   *.*                    LISTEN
tcp4       0      0  192.168.1.248.9000     *.*                    LISTEN
tcp6       0      0  fe80::1%lo0.9100       *.*                    LISTEN
`)
	got := ParseListening(out, 1024)
	want := map[int]bool{64201: true, 8092: true, 5199: true}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestDiff(t *testing.T) {
	old := map[int]bool{3000: true, 5173: true}
	current := map[int]bool{5173: true, 8080: true, 4000: true}
	added, removed := Diff(old, current)
	if !reflect.DeepEqual(added, []int{4000, 8080}) {
		t.Errorf("added = %v", added)
	}
	if !reflect.DeepEqual(removed, []int{3000}) {
		t.Errorf("removed = %v", removed)
	}
}

func TestParseForward(t *testing.T) {
	tests := []struct {
		spec    string
		want    Forward
		wantErr bool
	}{
		{"5173", Forward{5173, 5173}, false},
		{"8080:3000", Forward{8080, 3000}, false},
		{"0", Forward{}, true},
		{"abc", Forward{}, true},
		{"8080:", Forward{}, true},
		{"70000", Forward{}, true},
	}
	for _, tt := range tests {
		got, err := ParseForward(tt.spec)
		if (err != nil) != tt.wantErr || got != tt.want {
			t.Errorf("ParseForward(%q) = %v, %v", tt.spec, got, err)
		}
	}
}
