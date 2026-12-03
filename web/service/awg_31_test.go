package service

import (
	"encoding/json"
	"testing"

	"github.com/Jipok/wgctrl-go/wgtypes"
)

func rawAwgSettings(t *testing.T, input string) map[string]json.RawMessage {
	t.Helper()
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(input), &raw); err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestEnsureAwgObfuscationPreservesLegacyProfile(t *testing.T) {
	raw := rawAwgSettings(t, `{
		"jc":4,"jmin":8,"jmax":80,"s1":77,"s2":90,
		"h1":"1234567","h2":"2345678","h3":"3456789","h4":"4567890"
	}`)
	if !ensureAwgObfuscation(raw) {
		t.Fatal("expected legacy profile marker to be added")
	}
	if got := jsonString(raw["h1"]); got != "1234567" {
		t.Fatalf("legacy H1 changed: got %q", got)
	}
	if got := jsonString(raw["awgVersion"]); got != "1.0" {
		t.Fatalf("legacy version = %q, want 1.0", got)
	}
	if got := jsonString(raw["awgParamVersion"]); got != "1.0" {
		t.Fatalf("parameter marker = %q, want 1.0", got)
	}
	if ensureAwgObfuscation(raw) {
		t.Fatal("unchanged legacy profile should be idempotent")
	}
}

func TestEnsureAwgObfuscationGenerates31Profile(t *testing.T) {
	raw := rawAwgSettings(t, `{"awgVersion":"3.1"}`)
	if !ensureAwgObfuscation(raw) {
		t.Fatal("expected AWG 3.1 profile to be generated")
	}
	if got := jsonString(raw["awgParamVersion"]); got != "3.1" {
		t.Fatalf("parameter marker = %q, want 3.1", got)
	}
	for key, want := range map[string]string{"h1":"1", "h2":"2", "h3":"3", "h4":"4"} {
		if got := jsonString(raw[key]); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	for _, key := range []string{"s1", "s2", "s3", "s4"} {
		if got := string(raw[key]); got != "12" {
			t.Errorf("%s = %s, want 12", key, got)
		}
	}
	if _, err := wgtypes.ParseKey(jsonString(raw["headerProtectionKey"])); err != nil {
		t.Fatalf("invalid HeaderProtectionKey: %v", err)
	}
	if r := parseAwgRange(jsonString(raw["contentPaddingAddition"])); r.IsZero() {
		t.Fatal("ContentPaddingAddition was not generated")
	}
	if !jsonBool(raw["randomTrailers"]) || !jsonBool(raw["disableCookies"]) {
		t.Fatal("AWG 3.1 must enable RandomTrailers and DisableCookies")
	}
	if jsonString(raw["i1"]) == "" {
		t.Fatal("AWG 3.1 profile is missing I1")
	}
	key := jsonString(raw["headerProtectionKey"])
	if ensureAwgObfuscation(raw) {
		t.Fatal("unchanged AWG 3.1 profile should be idempotent")
	}
	if got := jsonString(raw["headerProtectionKey"]); got != key {
		t.Fatal("idempotent reconcile changed HeaderProtectionKey")
	}
}

func TestEnsureAwgObfuscationRegeneratesOnVersionChange(t *testing.T) {
	raw := rawAwgSettings(t, `{"awgVersion":"3.1"}`)
	ensureAwgObfuscation(raw)
	raw["awgVersion"], _ = json.Marshal("2.0")
	if !ensureAwgObfuscation(raw) {
		t.Fatal("changing generation must regenerate parameters")
	}
	if got := jsonString(raw["awgParamVersion"]); got != "2.0" {
		t.Fatalf("parameter marker = %q, want 2.0", got)
	}
	if jsonString(raw["headerProtectionKey"]) != "" {
		t.Fatal("AWG 2.0 must not retain the 3.x header-protection key")
	}
	if _, ok := raw["s3"]; !ok {
		t.Fatal("AWG 2.0 profile is missing S3")
	}
}

func TestAwg31ResolvedConfigAppliesKernelAttributes(t *testing.T) {
	raw := rawAwgSettings(t, `{"awgVersion":"3.1"}`)
	ensureAwgObfuscation(raw)
	encoded, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	var settings awgSettings
	if err := json.Unmarshal(encoded, &settings); err != nil {
		t.Fatal(err)
	}
	obfs := settings.resolveObfs()
	if err := obfs.validate(); err != nil {
		t.Fatalf("generated AWG 3.1 profile failed validation: %v", err)
	}
	var cfg wgtypes.Config
	obfs.apply(&cfg)
	if cfg.HeaderProtectionKey == nil || cfg.ContentPaddingAddition == nil {
		t.Fatal("AWG 3.1 header protection or content padding was not applied")
	}
	if cfg.RandomTrailers == nil || !*cfg.RandomTrailers {
		t.Fatal("AWG 3.1 RandomTrailers was not applied")
	}
	if cfg.DisableCookies == nil || !*cfg.DisableCookies {
		t.Fatal("AWG 3.1 DisableCookies was not applied")
	}
}
