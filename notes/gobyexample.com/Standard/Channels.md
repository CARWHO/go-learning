- Used to pass information between go processes. (e.g. go routines or just functions). Bit like a stack, bit like an array.

	- Syntax:
		- ch := make(chan string)
		- ch<- val: send, val := val <- ch: receive (use in func signature)
		- latestchannelcontent := <- ch 
		- <- ch wait until something from channel
		- done channel acts as effective feature flag
			- [[Context|context (ctx)]] can be used along side done channel (?)
		- channels can be buffered (ch_buflen5 := make(ch, string, 5))
	