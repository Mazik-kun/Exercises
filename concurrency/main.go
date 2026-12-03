package main

import (
	"errors"
	"fmt"
	"sync"
)

// import (
// 	"errors"
// 	"fmt"
// 	"time"
// )

// 	func source(values ...int) <-chan int {
// 	out := make(chan int)

// 	go func() {
// 		defer close(out)
// 		for _, value := range values {
// 			out <- value
// 		}
// 	}()

// 	return out
// 	}

func main() {
	// ch := make(chan int)

	// go func() {
	// 	ch <- 1
	// 	ch <- 2
	// 	ch <- 3
	// 	ch <- 4
	// 	ch <- 1
	// 	close(ch)
	// }()

	// fmt.Println(ReceiveIn(ch, 3))
	// // fmt.Println(SumStream(ch))
	// // fmt.Println(MinStream(ch))
	// fmt.Println(ReadExactlyTwo(ch))

	// nums := []int{1,4,6,5,3,7}
	// ch1 :=PrepareNumbers(nums)
	// fmt.Println(ReceiveIn(ch1, 3))


	// ch2 := BufferedSource(nums, 4)

	// var received []int
	// for v := range ch2 {
	// 	received = append(received, v)
	// }
	
	// fmt.Println("Получено из канала:", received)

	// ch3 := make(chan int)

	// nums3 := []int{1,2,4,5}
	// go func(){
	// 	for v := range ch3{
	// 		fmt.Println("получено:", v)
	// 	}
	// }()
	// SendAll(nums3, ch3)
	// close(ch3)

	// fmt.Println("разделитель")

	// ch4 := make(chan int)

	// go func() {
	// 	for i := 1; i <= 5; i++ {
	// 		ch4 <- i 
	// 		time.Sleep(10 * time.Millisecond)
	// 	}
	// 	close(ch4)
	// }()
	// // Drain(ch4) 
	// fmt.Println(FirstK(ch4, 3))
	
	// fmt.Println("разделитель")

	// left := []int{1, 2, 1, 3, 1}
	// right := []int{1, 4, 1, 5}
	// target := 1
	// cl, cr := CountInBoth(left, right, target)
	// fmt.Println(cl, cr)
	// fmt.Println("разделитель")

	// errA, errB := RunChecks(
	// 	func() error { return nil },
	// 	func() error { return nil },
	// )
	// fmt.Println(errA, errB)
	// fmt.Println("разделитель")

	// newCh := StartValue(func() int {
	// 	time.Sleep(1 * time.Second) 
	// 	return 42
	// })

	// for v := range newCh {
	// 	fmt.Println(v) 
	// }
	// fmt.Println("разделитель")
	// ch5 := make(chan int, 3)
	// ch5 <- 1
	// ch5 <- 2
	// ch5 <- 3
	// close(ch5) 

	// done := StartConsumer(ch5, func(v int) {
	// 	time.Sleep(1 * time.Millisecond)
	// 	fmt.Println("Обработано:", v*10)
	// })

	// <-done
	// fmt.Println("завершено")
	
	// newDone := StartCompletion(func(){
	// 	time.Sleep(1 * time.Second)
	// })

	// <-newDone
	// fmt.Println("new завершено")
	// <-newDone
	// fmt.Println("new завершено 2")

	// ch6 := make(chan string, 7)
	// ch6 <- "apple"
	// ch6 <- "Apple"
	// ch6 <- ""
	// ch6 <- "apple"
	// ch6 <- "banana"
	// ch6 <- ""
	// close(ch6)
	// fmt.Println(WordCounts(ch6))

	// ch17 := make(chan int, 4)
	// ch17 <- 1
	// ch17 <- 2
	// ch17 <- 5
	// ch17 <- 4
	// close(ch17)
	// fmt.Println(IsNonDecreasing(ch17))

	// square := func(x int) int { return x * x }
	// ch18 := Generate(3, square)

	// for v := range ch18 {
	// 	fmt.Println(v) 
	// }

	// 	ch19_1 := make(chan struct{})
	// ch19_2 := make(chan struct{})
	// ch19_3 := make(chan struct{})
	// go func() {
	// 	close(ch19_1)
	// 	close(ch19_2)
	// 	close(ch19_3)
	// }()
	// AwaitSignals([]<-chan struct{}{ch19_1, ch19_2, ch19_3})
	// fmt.Println("AwaitSignals completed")

	// fmt.Println("разделитель")

	// ch20_ready := make(chan struct{})
	// ch20_out := ReadAfterReady(ch20_ready, func() int { return 100 })
	// go func() {
	// 	ch20_ready <- struct{}{}
	// }()
	// fmt.Println(<-ch20_out)

	// fmt.Println("разделитель")

	// ch21_done := RunPairThenFinish(
	// 	func() { fmt.Println("first") },
	// 	func() { fmt.Println("second") },
	// 	func() { fmt.Println("finish") },
	// )
	// <-ch21_done

	// fmt.Println("разделитель")

	// ch22_out := StartBatch([]func() int{
	// 	func() int { return 1 },
	// 	func() int { return 2 },
	// 	func() int { return 3 },
	// })
	// for v := range ch22_out {
	// 	fmt.Println(v)
	// }

	// fmt.Println("разделитель")

	// ch23_out := StartCalculation(func() (int, error) {
	// 	return 42, nil
	// })
	// fmt.Println(<-ch23_out)

	// fmt.Println("разделитель")

	// ch24_out := make(chan int)
	// ch24_processed := make(chan struct{})
	// go func() {
	// 	val := <-ch24_out
	// 	fmt.Println("Received:", val)
	// 	close(ch24_processed)
	// }()
	// SendAndWait(55, ch24_out, ch24_processed)

	// fmt.Println("разделитель")

	// ch25_1 := make(chan int, 3)
	// ch25_1 <- 2
	// ch25_1 <- 10
	// ch25_1 <- 20
	// close(ch25_1)
	// res25, err25 := ReadFrame(ch25_1)
	// fmt.Println(res25, err25)

	// ch25_2 := make(chan int, 1)
	// ch25_2 <- -1
	// close(ch25_2)
	// _, err25_2 := ReadFrame(ch25_2)
	// fmt.Println(err25_2)

	// fmt.Println("разделитель")

	// ch26 := make(chan string, 5)
	// ch26 <- "a"
	// ch26 <- "start"
	// ch26 <- "b"
	// ch26 <- "start"
	// ch26 <- "c"
	// close(ch26)
	// fmt.Println(AfterMarker(ch26, "start"))

	// start := time.Now()
	// local, background := RunAlongside(
	// 	func() int {
	// 		fmt.Println("local завершилась")
	// 		return 10
	// 	},
	// 	func() int {
	// 		time.Sleep(2 * time.Second)
	// 		fmt.Println("background завершилась")
	// 		return 20
	// 	},
	// )
	// fmt.Println("Результаты:", local, background)
	// fmt.Println("Время:", time.Since(start))

	// pairs, err := PairStreams(
	// 	source(10, 20),
	// 	source(1, 2),
	// )
	// fmt.Println(pairs, err)

	// fmt.Println("Тест 1: Нормальный поток")
	// ch28 := make(chan SectionItem, 5)
	// ch28 <- SectionItem{Value: 10, End: false}
	// ch28 <- SectionItem{Value: 20, End: false}
	// ch28 <- SectionItem{Value: 99, End: true} // 99 игнорируется
	// ch28 <- SectionItem{Value: 30, End: false}
	// ch28 <- SectionItem{Value: 98, End: true}
	// close(ch28)
	// // Ожидается: [[10 20] [30]] <nil>
	// fmt.Println(ReadSections(ch28))

	// fmt.Println("Тест 2: Пустые разделы")
	// ch29 := make(chan SectionItem, 3)
	// ch29 <- SectionItem{Value: 1, End: true}
	// ch29 <- SectionItem{Value: 2, End: true}
	// ch29 <- SectionItem{Value: 3, End: true}
	// close(ch29)
	// // Ожидается: [[] [] []] <nil> (три пустых раздела)
	// fmt.Println(ReadSections(ch29))

	// fmt.Println("Тест 3: Незавершенный раздел")
	// ch30 := make(chan SectionItem, 2)
	// ch30 <- SectionItem{Value: 10, End: false}
	// ch30 <- SectionItem{Value: 20, End: false}
	// close(ch30)
	// // Ожидается: [] незавершенный раздел
	// fmt.Println(ReadSections(ch30))

	// fmt.Println("Тест 4: Пустой канал")
	// ch31 := make(chan SectionItem)
	// close(ch31)
	// // Ожидается: [] <nil>
	// fmt.Println(ReadSections(ch31))
	// fmt.Println("разделитель")
	// ch29_1 := make(chan int, 5)
	// ch29_1 <- 1
	// ch29_1 <- 2
	// ch29_1 <- 3
	// ch29_1 <- 4
	// ch29_1 <- 5
	// close(ch29_1)
	// fmt.Println(LastK(ch29_1, 3))

	// ch29_2 := make(chan int, 2)
	// ch29_2 <- 10
	// ch29_2 <- 20
	// close(ch29_2)
	// fmt.Println(LastK(ch29_2, 5))

	// ch29_3 := make(chan int, 3)
	// ch29_3 <- 1
	// ch29_3 <- 2
	// ch29_3 <- 3
	// close(ch29_3)
	// fmt.Println(LastK(ch29_3, 0))

	// ch29_4 := make(chan int, 3)
	// ch29_4 <- 1
	// ch29_4 <- 2
	// ch29_4 <- 3
	// close(ch29_4)
	// fmt.Println(LastK(ch29_4, 3))

	// ch29_5 := make(chan int)
	// close(ch29_5)
	// fmt.Println(LastK(ch29_5, 2))
	// fmt.Println("разделитель")
	// ch30_1 := make(chan int, 3)
	// ch30_1 <- 1
	// ch30_1 <- 2
	// ch30_1 <- 3
	// close(ch30_1)
	// fmt.Println(ApplyUntilError(ch30_1, func(v int) error { return nil }))

	// ch30_2 := make(chan int, 4)
	// ch30_2 <- 1
	// ch30_2 <- 2
	// ch30_2 <- 3
	// ch30_2 <- 4
	// close(ch30_2)
	// callCount := 0
	// err30 := ApplyUntilError(ch30_2, func(v int) error {
	// 	callCount++
	// 	if v == 2 {
	// 		return errors.New("error at 2")
	// 	}
	// 	return nil
	// })
	// fmt.Println(err30, "calls:", callCount)

	// ch30_3 := make(chan int)
	// close(ch30_3)

	
	// fmt.Println(ApplyUntilError(ch30_3, func(v int) error { return nil }))

	// fmt.Println("разделитель")
	// 	parts1 := [][][]int{
	// 	{{1, 2}, {3}},
	// 	{{4}, {5, 6}},
	// 	{{7, 8, 9}},
	// }
	// sumFunc := func(part [][]int) int {
	// 	sum := 0
	// 	for _, row := range part {
	// 		for _, v := range row {
	// 			sum += v
	// 		}
	// 	}
	// 	return sum
	// }
	// fmt.Println(AnalyzeParts(parts1, sumFunc))

	// fmt.Println("разделитель")

	// fmt.Println(AnalyzeParts([][][]int{}, sumFunc))

	// fmt.Println("разделитель")

	// parts2 := [][][]int{
	// 	{},
	// 	{{1}},
	// 	{{1, 1}, {1, 1}},
	// }
	// fmt.Println(AnalyzeParts(parts2, func(part [][]int) int { return len(part) }))

	// nums32_1 := []int{1, 2, 3, 4, 5, 6}
	// fmt.Println(FindFirst(nums32_1, 4))

	// 	chunks1 := [][][]int{
	// 	{{1, 2}, {3}},
	// 	{{4}, {1, 5}},
	// 	{{1, 2, 3}},
	// }
	// fmt.Println(CountChunks(chunks1))
	// fmt.Println("разделитель")
	// fmt.Println(CountChunks([][][]int{}))
	// fmt.Println("разделитель")
	// chunks2 := [][][]int{
	// 	{},
	// 	{{10}},
	// 	{{10, 20}},
	// }
	// fmt.Println(CountChunks(chunks2))

	// Soo()
	// r1, r2, r3 := make(chan struct{}), make(chan struct{}), make(chan struct{})
	// close(r3)
	// close(r1)
	// close(r2)
	// gatedChecks := []GatedCheck{
	// 	{Ready: r1, Check: func() error { return nil }},
	// 	{Ready: r2, Check: func() error { return errors.New("fail 2") }},
	// 	{Ready: r3, Check: func() error { return nil }},
	// }
	// fmt.Println(RunReadyChecks(gatedChecks))
	
	// requestIDs := []string{"req-C", "req-B", "req-A", "req-D"}
	// in := make(chan Reply)

	// go func() {
	// 	in <- Reply{ID: "req-C", Value: 300}
	// 	in <- Reply{ID: "req-A", Value: 100}
	// 	in <- Reply{ID: "req-B", Value: 200}
	// 	close(in)
	// }()

	// fmt.Println(MatchReplies(requestIDs, in))
	
	// in1 := make(chan ResultPart)
	// go func() {
	// 	in1 <- ResultPart{Index: 2, Values: []int{40, 50}}
	// 	in1 <- ResultPart{Index: 0, Values: []int{10, 20}}
	// 	in1 <- ResultPart{Index: 1, Values: []int{}}
	// 	close(in1)
	// }()

	// fmt.Println(JoinParts(in1, 3))
	// checks1 := []func() bool{
	// 	func() bool { return true },
	// 	func() bool { return false },
	// 	func() bool { return false },
	// }
	// fmt.Println(CheckQuorum(checks1, 2))

	// 40
	fmt.Println(CheckQuorum([]func() bool{
		func() bool { return true },
		func() bool { return false },
		func() bool { return true },
	}, 2))
	fmt.Println("разделитель")

	// 41
	ch41 := make(chan string, 2)
	ch41 <- "ok"
	ch41 <- "fail"
	close(ch41)
	fmt.Println(ApplyAll(ch41, func(s string) error {
		if s == "fail" { return errors.New("err") }
		return nil
	}))
	fmt.Println("разделитель")

	// 42
		ch42 := make(chan int, 4)
	ch42 <- -1
	ch42 <- 2
	ch42 <- -3
	ch42 <- 4
	close(ch42)

	neg42, pos42 := RouteBySign(ch42)

	var wg sync.WaitGroup
	wg.Add(2)

	// Читаем neg42 в фоне
	go func() {
		defer wg.Done()
		for v := range neg42 {
			fmt.Print("neg:", v, " ")
		}
	}()

	// Читаем pos42 в фоне
	go func() {
		defer wg.Done()
		for v := range pos42 {
			fmt.Print("pos:", v, " ")
		}
	}()

	wg.Wait()
	fmt.Println()

	// 43
	ch43 := make(chan int, 2)
	ch43 <- 1
	ch43 <- 2
	close(ch43)
	fmt.Println(CheckThenApply(ch43, func(v int) error {
		if v == 2 { return errors.New("check err") }
		return nil
	}, func(v int) error { return nil }))
	fmt.Println("разделитель")

	// 44
	ch44 := make(chan int, 3)
	ch44 <- 1
	ch44 <- 2
	ch44 <- 3
	close(ch44)
	out44 := TransformStream(ch44, func(v int) (int, error) {
		if v == 2 { return 0, errors.New("err") }
		return v * 10, nil
	})
	for o := range out44 { fmt.Println(o) }
	fmt.Println("разделитель")

	// 45
	ch45 := make(chan Outcome45, 3)
	ch45 <- Outcome45{Value: 10, Err: nil}
	ch45 <- Outcome45{Value: 0, Err: errors.New("err1")}
	ch45 <- Outcome45{Value: 0, Err: nil}
	close(ch45)
	vals45, errs45 := PartitionResults(ch45)
	fmt.Println(vals45, errs45)
	fmt.Println("разделитель")

	// 46
	ch46 := make(chan error, 3)
	ch46 <- nil
	ch46 <- errors.New("first")
	ch46 <- errors.New("second")
	close(ch46)
	fmt.Println(FirstError(ch46))
	fmt.Println("разделитель")

	// 47
	a47 := make(chan int, 2)
	a47 <- 1
	a47 <- 2
	close(a47)
	b47 := make(chan int, 2)
	b47 <- 3
	b47 <- 4
	close(b47)
	fmt.Println(SumSources(a47, b47))

	c47 := make(chan int, 2)
	c47 <- 5
	c47 <- 5
	close(c47)
	fmt.Println(SumSources(c47, c47))
	fmt.Println("разделитель")

	// 48
	i48, e48 := BuildFromTwo(
		func() (int, error) { return 2, nil },
		func() (int, error) { return 3, nil },
		func(a, b int) (int, error) { return a + b, nil },
	)
	fmt.Println(i48, e48)
	fmt.Println("разделитель")

	// 49
	res49 := StartResource(
		func() (int, error) { return 1, nil },
		func(v int) error { return nil },
		func(v int) error { return nil },
	)
	fmt.Println(<-res49)
	fmt.Println("разделитель")

	// 50
	res50 := StartAuditedLoad(
		func() (int, error) { return 10, nil },
		func(v int) error { return nil },
	)
	fmt.Println(<-res50)
	fmt.Println("разделитель")
}