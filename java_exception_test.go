package jni

import (
	"errors"
	"fmt"
	"testing"

	"github.com/AndroidGoLab/jni/internal/jnierr"
)

func TestJavaExceptionErrorsAs(t *testing.T) {
	var inner error = &jnierr.JavaException{ClassName: "java.lang.SecurityException", Message: "denied"}
	wrapped := fmt.Errorf("calling foo: %w", inner)

	var je *JavaException
	if !errors.As(wrapped, &je) {
		t.Fatalf("errors.As did not match %T", inner)
	}
	if je.ClassName != "java.lang.SecurityException" || je.Message != "denied" {
		t.Fatalf("unexpected fields: %+v", je)
	}
	if got, want := inner.Error(), "java java.lang.SecurityException: denied"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
	if got, want := (&JavaException{ClassName: "java.lang.Foo"}).Error(), "java java.lang.Foo"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}
