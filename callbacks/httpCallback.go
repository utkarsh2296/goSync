package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Register a callback for path "/hello"
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello, callback!")
	})

	// Register another callback
	http.HandleFunc("/bye", sayBye)

	fmt.Println("Server listening on :8080")
	http.ListenAndServe(":8080", nil)
}

// This function is also a callback
func sayBye(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Goodbye!")
}

/*
	http.HandleFunc("/hello", func(...)) → registers a callback inline.

	http.HandleFunc("/bye", sayBye) → registers a named function as callback.

	When you visit /hello, the router executes that callback.

	O/P:
PS C:\Users\Utkarsh_Dubey\GolandProjects\AllAboutGo>  curl http://localhost:8080/bye

	StatusCode        : 200
	StatusDescription : OK
	Content           : Goodbye!

	RawContent        : HTTP/1.1 200 OK
						Content-Length: 9
						Content-Type: text/plain; charset=utf-8
						Date: Mon, 18 Aug 2025 13:30:32 GMT

						Goodbye!

	Forms             : {}                                                                                                                                                             Headers           : {[Content-Length, 9], [Content-Type, text/plain; charset=utf-8], [Date, Mon, 18 Aug 2025 13:30:32 GMT]}                                                        Images            : {}                                                                                                                                                             InputFields       : {}
	Links             : {}
	ParsedHtml        : mshtml.HTMLDocumentClass
	RawContentLength  : 9


	PS C:\Users\Utkarsh_Dubey\GolandProjects\AllAboutGo>  curl http://localhost:8080/hello


	StatusCode        : 200
	StatusDescription : OK
	Content           : Hello, callback!

	RawContent        : HTTP/1.1 200 OK
						Content-Length: 17
						Content-Type: text/plain; charset=utf-8
						Date: Mon, 18 Aug 2025 13:31:18 GMT

						Hello, callback!

	Forms             : {}
	Headers           : {[Content-Length, 17], [Content-Type, text/plain; charset=utf-8], [Date, Mon, 18 Aug 2025 13:31:18 GMT]}
	Images            : {}
	InputFields       : {}
	Links             : {}
	ParsedHtml        : mshtml.HTMLDocumentClass
	RawContentLength  : 17
*/
