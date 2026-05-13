- Used to create a http server on a port 
- 1. Create handler function, 2. Pass URL to specific handler func. (When you visit URL X, you get Y from handler function)
- Function handlers used to respond to certain queries to the server (e.g. using curl)
- Need to open, function handler then close
  
	- Syntax:
		- func hello(w http.ResponseWriter, req astrix http.Request)
			ctx := req.Context()
		select {
			case X:
				Y
			// use [[Context|context (ctx)]] to check for user cancel
			case <-ctx.Done()
				Z
			}
		func main() {
			http.HandleFunc("/hello", hello)
		}