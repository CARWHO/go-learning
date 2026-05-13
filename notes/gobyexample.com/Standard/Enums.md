- An enum is a fixed list of named values that represent all the valid options. Like a pending, cancelled and complete status. These have numerical sequences.
- Not a native type in go, has to be created via utilizing [[Struct]].

- Syntax:
	- const {
		stopped = iota 
		pending
		started
		}