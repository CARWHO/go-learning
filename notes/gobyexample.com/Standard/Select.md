- Used to wait on first possible case statement. Constantly used alongside [[Channels]]
  
	- Syntax: 
		- select {
			case var1 := <- ch1:
			fmt.Println("got what I want")
			case var2 := <- ch1:
			fmt.Println("got what I want 2")
			default:
				fmt.Println("didnt get what I want")
			}