// package main

// import (
// 	"fmt"
// 	"sync"
// )

// func main() {
// 	var balance int

// 	var wg sync.WaitGroup
// 	var mu sync.Mutex
// 	ch := make(chan string)

// 	for i := 0; i < 10000; i++ {
// 		wg.Add(1)
// 		go func() {
// 			defer wg.Done()
// 			mu.Lock()
// 			balance += 10
// 			mu.Unlock()
// 		}()

// 	}
// 	wg.Wait()
// 	fmt.Println(balance)
// }

// package main

// import (
// 	"fmt"
// 	"sync"
// )

// func sendEmail(name string, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	fmt.Println("Sending email to", name)

// 	// time.Sleep(2 * time.Second)

// 	fmt.Println("Email sent to", name)
// }
// func main() {

// 	var wg sync.WaitGroup

// 	// users := []string{
// 	// 	"User1",
// 	// 	"User2",
// 	// 	"User3",
// 	// }

// 	// for _, user := range users {

// 	wg.Add(3)

// 	go sendEmail("user1", &wg)
// 	go sendEmail("user1", &wg)
// 	go sendEmail("user1", &wg)

// 	wg.Wait()

// 	fmt.Println("All emails sent")

// }

//recrussion

// package main

// import (
// 	"fmt"
// 	"sync"
// )

// func count(n int) {
// 	if n == 10 {
// 		return
// 	}
// 	fmt.Println(n)
// 	count(n + 1)
// }

// func main() {
// 	var wg sync.WaitGroup
// 	wg.Add(3)
// 	go func() {
// 		defer wg.Done()
// 		count(3)
// 	}()
// 	go func() {
// 		defer wg.Done()
// 		count(3)
// 	}()
// 	go func() {
// 		defer wg.Done()
// 		count(3)
// 	}()

//		wg.Wait()
// //	}
// package main

// import "fmt"

// func factorial(n int) int {
// 	if n == 1 {
// 		return 1
// 	}

// 	return n * factorial(n-1)
// }

// func main() {
// 	fmt.Println(factorial(5))
// }

// package main

// import "fmt"

// func revere(s string) string {
// 	if len(s) <= 1 {
// 		return s
// 	}
// 	return revere(s[1:]) + string(s[0])
// }
// func main() {
// 	fmt.Println(revere("hashin"))
// }

// package main

// import (
// 	"fmt"
// 	"sync"
// )

// func worker(id int, jobs <-chan int, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	for job := range jobs {
// 		fmt.Printf("Worker %d processing Job %d\n", id, job)
// 	}
// }

// func main() {
// 	jobs := make(chan int)

// 	var wg sync.WaitGroup

// 	for i := 1; i <= 3; i++ {
// 		wg.Add(1)
// 		go worker(i, jobs, &wg)
// 	}

// 	for j := 1; j <= 1; j++ {
// 		jobs <- j
// 	}

// 	close(jobs)

// 	wg.Wait()
// }

// package main

// import (
// 	"fmt"
// 	"sync"
// )

// func Even(oddch, evench chan int, wg *sync.WaitGroup) {
// 	defer wg.Done()
// 	for i := 2; i <= 10; i += 2 {
// 		<-evench
// 		fmt.Println("even :", i)

// 		if i != 10 {
// 			oddch <- 1
// 		}
// 	}
// }
// func Odd(oddch, evench chan int, wg *sync.WaitGroup) {
// 	defer wg.Done()
// 	for i := 1; i <= 9; i += 2 {
// 		<-oddch
// 		fmt.Println("Odd :", i)

// 		evench <- 1

// 	}
// }

// func main() {
// 	var wg sync.WaitGroup
// 	oddch := make(chan bool)
// 	evench := make(chan bool)

// 	wg.Add(2)
// 	go Odd(oddch, evench, &wg)
// 	go Even(oddch, evench, &wg)

// 	oddch<-true
// }

// package main

// import (
// 	"fmt"
// 	"sync"
// )

// func odd(ch chan bool, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	for i := 1; i <= 9; i += 2 {
// 		<-ch
// 		fmt.Println(i)
// 		ch <- true
// 	}
// }

// func even(ch chan bool, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	for i := 2; i <= 10; i += 2 {
// 		<-ch
// 		fmt.Println(i)

// 		if i != 10 {
// 			ch <- true
// 		}
// 	}
// }

// func main() {
// 	var wg sync.WaitGroup

// 	ch := make(chan bool)

// 	wg.Add(2)

// 	go odd(ch, &wg)
// 	go even(ch, &wg)

// 	ch <- true
// 	wg.Wait()
// }

// package main

// import "fmt"

// func revere(s string) string {
// 	if len(s) <= 1 {
// 		return s
// 	}
// 	return revere(s[1:]) + string(s[0])
// }
// func main() {
// 	fmt.Println(revere("hashin"))
// }

// package main

// import (
// 	"fmt"
// 	"sync"
// )

// func worker(id int, jobs <-chan int, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	for job := range jobs {
// 		fmt.Printf("Worker %d processing Job %d\n", id, job)
// 	}
// }

// func main() {
// 	jobs := make(chan int)

// 	var wg sync.WaitGroup

// 	for i := 1; i <= 3; i++ {
// 		wg.Add(1)
// 		go worker(i, jobs, &wg)
// 	}

// 	for j := 1; j <= 1; j++ {
// 		jobs <- j
// 	}

// 	close(jobs)

// 	wg.Wait()
// // }

// package main

// import (
// 	"fmt"
// 	"sync"
// )

// func Even(oddch, evench chan int, wg *sync.WaitGroup) {
// 	defer wg.Done()
// 	for i := 2; i <= 10; i += 2 {
// 		<-evench
// 		fmt.Println("even :", i)

// 		if i != 10 {
// 			oddch <- 1
// 		}
// 	}
// }
// func Odd(oddch, evench chan int, wg *sync.WaitGroup) {
// 	defer wg.Done()
// 	for i := 1; i <= 9; i += 2 {
// 		<-oddch
// 		fmt.Println("Odd :", i)

// 		evench <- 1

// 	}
// }

// func main() {
// 	var wg sync.WaitGroup
// 	oddch := make(chan int)
// 	evench := make(chan int)

// 	wg.Add(2)
// 	go Odd(oddch, evench, &wg)
// 	go Even(oddch, evench, &wg)

// 	oddch <- 1
// 	wg.Wait()
// // }

// package main

// import "fmt"

// func countDuplicate(s string) {
// 	str := make(map[rune]int)

// 	for _, v := range s {
// 		str[v]++
// 	}

// 	for i, m := range str {
// 		fmt.Println("freequency: ", string(i), m)
// 	}

// }

// func main() {
// 	countDuplicate("hashin")
// }

package main

import "fmt"

func reverce(st string) string {

	str := []rune(st)
	left := 0
	right := len(str) - 1

	for left < right {
		str[left], str[right] = str[right], str[left]

		left++
		right--

	}
	return (string(str))
}
func main() {
	res := reverce("Hashin")
	fmt.Println(res)
}
