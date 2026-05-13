- No large differences to structs in other languages. Useful things for go [[Struct]]:
	- Struct embedding can be used to share/ inherit all properties
	  
		- type container struct {
			a int,
			base struct
			}

		- type base struct {
			b int
			c int
			}

		- var := container.base.c (?) 
		