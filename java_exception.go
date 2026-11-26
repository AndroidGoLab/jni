package jni

import "github.com/AndroidGoLab/jni/internal/jnierr"

// JavaException is the error returned when a JNI call leaves a pending
// Java exception. Match it with errors.As to read the Java class name
// (for example "java.lang.SecurityException") and the exception message.
type JavaException = jnierr.JavaException
