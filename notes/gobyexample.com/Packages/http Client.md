- Used to talk/ extract info from responses from http hosted server (resp.user.info(?))
  
	- Syntax
		- resp, err := http.Get("URL")
		- if err != nil {
			panic(err)
		}
		- defer resp.Body.Close()
		- scanner := bufio.NewScanner(resp.Body)
		- for i := 0; scanner.Scan() && i < 10; i++{
				fmt.Println(scanner.Text())
			}