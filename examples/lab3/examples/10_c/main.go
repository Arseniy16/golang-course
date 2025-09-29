package main

// #include <stdio.h>
// #include <stdlib.h>
//
// static void myprint(char* s) {
//   printf("hello from stdio, %s!\n", s);
// }
import "C"
import "unsafe"

func main() {
	cs := C.CString("user")
	C.myprint(cs)
	C.free(unsafe.Pointer(cs))
}
