package clients3

import (
	"context"
	"testing"
)

func TestPresignRequiresPositiveTTL(t *testing.T) {
	c := &Client[*CredentialsStatic[Default]]{bucket: "b"}
	_, err := c.PresignGet(context.Background(), "k", 0)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCleanKeyRequired(t *testing.T) {
	c := &Client[*CredentialsStatic[Default]]{bucket: "b"}
	err := c.Put(context.Background(), "", nil, PutOptions{})
	if err == nil {
		t.Fatal("expected key error")
	}
}

func TestBuildUsePathStyle(t *testing.T) {
	tests := []struct {
		name string
		set  UsePathStyle
		want bool
	}{
		{"explicit true yields path-style", UsePathStyle(true), true},
		{"explicit false yields virtual-host", UsePathStyle(false), false},
		{"zero-value config yields virtual-host", UsePathStyle(false), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config[*CredentialsStatic[Default]]{
				Bucket:       "b",
				UsePathStyle: tt.set,
			}
			got, err := cfg.Build()
			if err != nil {
				t.Fatal(err)
			}
			c := got.(*Client[*CredentialsStatic[Default]])
			if c.pathStyle != tt.want {
				t.Fatalf("pathStyle = %v, want %v", c.pathStyle, tt.want)
			}
		})
	}
}
