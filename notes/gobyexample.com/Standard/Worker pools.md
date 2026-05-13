- Used to schedule worker functions against jobs. Jobs and workers are [[Channels]] that get acted on when channel has content.

- Syntax:
	- func worker() {
		...
		}

	- workers := make(ch, string, 5)
	- jobs := make(ch, string, 20)

	- //create jobs
	- //do jobs