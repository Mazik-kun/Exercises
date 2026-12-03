package main

import "sync"

func BuildFromTwo(left, right func() (int, error), build func(int, int) (int, error)) (int, error) {
	var wg sync.WaitGroup
	wg.Add(2)
	var iLeft, iRight, iBuild int
	var errLeft, errRight, errBuild error
	go func(){
		defer wg.Done()
		iLeft, errLeft = left()	
	}()
	go func(){
		defer wg.Done()
		iRight, errRight = right()	
	}()

	wg.Wait()
	if errLeft != nil{
		return 0, errLeft
	}else if errRight != nil{
		return 0, errRight
	}
	iBuild, errBuild = build(iLeft, iRight)
	if errBuild != nil{
		return 0, errBuild
	}
	return iBuild, nil

}