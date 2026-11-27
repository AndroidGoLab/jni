package jni

import "github.com/AndroidGoLab/jni/internal/jnierr"

// JavaException is the error returned when a JNI call leaves a pending
// Java exception. It has two fields: ClassName, the Java class name
// (for example "java.lang.SecurityException"), and Message, the
// exception message (empty if the exception has none). Its Error text
// is "java <ClassName>: <Message>", or "java <ClassName>" without a
// message.
//
// Example:
//
//	var je *jni.JavaException
//	if errors.As(err, &je) && je.ClassName == "java.lang.SecurityException" {
//		log.Printf("permission denied: %s", je.Message)
//	}
type JavaException = jnierr.JavaException
