package main

type Outcome44 struct { Value int; Err error }

func TransformStream(in <-chan int, transform func(int) (int, error)) <-chan Outcome44{
	ch := make(chan Outcome44)
	
	go func(){
		for v := range in{
			tr, err := transform(v)
			if err != nil{
				tr = 0
			}
			ch <- Outcome44{Value: tr, Err: err}
		}
		close(ch)
	}()
	return ch
}