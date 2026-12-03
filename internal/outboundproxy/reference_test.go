package outboundproxy

import "testing"

func TestManagedReferenceIsPersistableButNotExecutable(t *testing.T) {
	config, err := Decode(`{"mode":"custom","proxy_id":42}`)
	if err != nil {
		t.Fatalf("decode managed reference: %v", err)
	}
	encoded, err := Encode(config)
	if err != nil || encoded != `{"mode":"custom","proxy_id":42}` {
		t.Fatalf("reference round trip = %q, %v", encoded, err)
	}
	if _, err := Resolve(&config, nil, nil, nil); err == nil {
		t.Fatal("unresolved reference must not reach the network")
	}
}

func TestProxyCanonicalIdentityNormalizesHostAndDefaultPort(t *testing.T) {
	left, err := CanonicalConnection(Config{Mode: ModeCustom, URL: "http://EXAMPLE.COM:080/"})
	if err != nil {
		t.Fatal(err)
	}
	right, err := CanonicalConnection(Config{Mode: ModeCustom, URL: "http://example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if left != right {
		t.Fatalf("equivalent endpoints were not normalized: %#v / %#v", left, right)
	}
}

func TestCanonicalConnectionPreservesIPv6ZoneCase(t *testing.T) {
	kept, err := CanonicalConnection(Config{Mode: ModeCustom, URL: "https://[FE80::1%25Eth0]:443"})
	if err != nil {
		t.Fatal(err)
	}
	want := "https://[fe80::1%25Eth0]"
	if kept.URL != want {
		t.Fatalf("CanonicalConnection() URL = %q, want %q", kept.URL, want)
	}
	other, err := CanonicalConnection(Config{Mode: ModeCustom, URL: "https://[fe80::1%25eth0]"})
	if err != nil {
		t.Fatal(err)
	}
	if kept == other {
		t.Fatalf("zone case was folded: %#v", kept)
	}
}
