package main

func CheckThenApply(in <-chan int, check, apply func(int) error) []error{
	errs := []error{}
	
	for v := range in{
		err := check(v); if err != nil{
			errs = append(errs, err)
		}else{
			errs = append(errs, apply(v))
		}
	}
	return errs
}