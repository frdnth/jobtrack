package main

import "testing"

func TestParseAddr(t *testing.T) { // M1-T08
	for _, c := range []struct{ addr, listen, err string }{
		{"127.0.0.1:4545", "127.0.0.1:4545", ""},
		{"localhost:0", "127.0.0.1:0", ""},
		{"0.0.0.0:4545", "", "Address 0.0.0.0:4545 is not a loopback address; use 127.0.0.1"},
		{":4545", "", "Address :4545 is not a loopback address; use 127.0.0.1"},
		{"192.168.1.5:4545", "", "Address 192.168.1.5:4545 is not a loopback address; use 127.0.0.1"},
		{"4545", "", "Address 4545 is not valid; use one like 127.0.0.1:4545"},
	} {
		listen, err := parseAddr(c.addr)
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		if listen != c.listen || msg != c.err {
			t.Errorf("%s: %q, %q; want %q, %q", c.addr, listen, msg, c.listen, c.err)
		}
	}
}
