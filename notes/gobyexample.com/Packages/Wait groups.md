- Wait groups are part of the sync package. Wait groups allow waiting for a number of worker functions to be ran. 
	
	- Syntax: 
		- func worker(i) {
			...
		}

		- var wg sync.WaitGroup
		- for i := 0; i < 10; i++{
			wg.Go(func()
				worker(i))
			}
		wg.Wait()