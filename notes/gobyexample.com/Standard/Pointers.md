- By default go is pass-by-value. Pointers let you pass a reference so the function can modify the original.
  
	- Syntax:
		- func zeroval (i int){
			val := 0 
			}
		- func zeroptr (iptr astrix int){
			astrix i := 0
			}
		- i := 1
		- zeroval(i)
		- print(i) // prints 1
		- zeroptr(& i)
		- print(i) // prints 0