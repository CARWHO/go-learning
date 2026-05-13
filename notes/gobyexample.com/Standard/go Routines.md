- Useful for spawning internal go processes for doing a number of the same task in parallel.

	- Syntax: go func() {
		  for {
			  fmt.Println("test")
		  }
	  }()
	