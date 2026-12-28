package fsthttp

import (
	"reflect"
	"testing"
)

func TestBackendSSLCompatibility(t *testing.T) {
	b := &Backend{isTLS: true, tlsMinVersion: TLSVersion1_2, tlsMaxVersion: TLSVersion1_3}
	if !b.IsTLS() || b.IsSSL() != b.IsTLS() {
		t.Errorf("IsTLS() = %v, IsSSL() = %v, want true", b.IsTLS(), b.IsSSL())
	}
	if b.TLSMinVersion() != TLSVersion1_2 || b.SSLMinVersion() != b.TLSMinVersion() {
		t.Errorf("TLSMinVersion() = %v, SSLMinVersion() = %v, want TLS 1.2", b.TLSMinVersion(), b.SSLMinVersion())
	}
	if b.TLSMaxVersion() != TLSVersion1_3 || b.SSLMaxVersion() != b.TLSMaxVersion() {
		t.Errorf("TLSMaxVersion() = %v, SSLMaxVersion() = %v, want TLS 1.3", b.TLSMaxVersion(), b.SSLMaxVersion())
	}
}

func TestBackendOptionsSSLCompatibility(t *testing.T) {
	opts := NewBackendOptions()
	if opts.UseSSL(true) != opts || !reflect.DeepEqual(opts, NewBackendOptions().UseTLS(true)) {
		t.Error("UseSSL should return the receiver and configure it like UseTLS")
	}
	opts = NewBackendOptions()
	if opts.SSLMinVersion(TLSVersion1_2) != opts || !reflect.DeepEqual(opts, NewBackendOptions().TLSMinVersion(TLSVersion1_2)) {
		t.Error("SSLMinVersion should return the receiver and configure it like TLSMinVersion")
	}
	opts = NewBackendOptions()
	if opts.SSLMaxVersion(TLSVersion1_3) != opts || !reflect.DeepEqual(opts, NewBackendOptions().TLSMaxVersion(TLSVersion1_3)) {
		t.Error("SSLMaxVersion should return the receiver and configure it like TLSMaxVersion")
	}
}
