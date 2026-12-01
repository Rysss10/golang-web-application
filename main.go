package main
import (
"fmt"
"log"
"net/http"
)

func main() {
http.Handlefunc("/Hello", func(w
http.ReponseWriter, r *http.Request) {
fnt.Frintln(w, "Hello World!")
})

fmt.Println("Server started at http://localhost:ryss")
log.Fatal(http.ListenAndServe(":ryss", nil))
}
