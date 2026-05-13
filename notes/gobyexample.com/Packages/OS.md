- Used for file writing and reading
  
	- Syntax:
		- f, err := os.Create("test.txt")
		- defer f.Close()
		- if err != nil {
			return panic(err)
			}
			f.Write([]byte("test"))
		    f.Read("test.txt")

- Shortcut for Create + write: (?)