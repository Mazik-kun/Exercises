package main

func RouteBySign(in <-chan int) (<-chan int, <-chan int){
	posChan := make(chan int)
	negChan := make(chan int)
	
	go func(){
		for v := range in{
			if v < 0{
				negChan <- v
			}else{
				posChan <- v
			}
		}
		close(negChan)
		close(posChan)
	}()
	
	return negChan, posChan
}