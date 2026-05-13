- Used to recognise text expressions. E.g. p([a-z]+)ch recognizes any word: p ... ch. 
- This can be used to evaluate for true of false.

	- Syntax:
		- r, _ := regexp.Compile("p([a-z]+)ch")
		- r.matchString("peach")
		- r.findString("peach", "puzzle")
		- ... 