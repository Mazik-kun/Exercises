package main

type Outcome45 struct { Value int; Err error }

func PartitionResults(in <-chan Outcome45) ([]int, []error){
	errs := []error{}
	ints := []int{}

	for v := range in {
		if v.Err != nil{
			errs = append(errs, v.Err)
		}else{
			ints = append(ints, v.Value)
		}
	}
	return  ints, errs
}