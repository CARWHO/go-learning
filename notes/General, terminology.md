- Anonymous functions: These are used when we want to compartmentalize code inside of functions without extracting new functions. This is a good idea when we don't think we will reuse a func again. 

- Function literals: Assigning a function to a variable is a function literal. This is different to a string literal (assigning a string to a var).

- Double returns: If an action that uses an external package can return an err it probably will. E.g. err, output := f.Read(). 
	- Use: Err != nil check

- go must have dependency file (go.mod). Generate with go mod init {directory}