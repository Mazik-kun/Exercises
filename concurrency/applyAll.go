package main

func ApplyAll(in <-chan string, apply func(string) error) []error {
	errs := []error{}
	for v := range in {
		errs = append(errs, apply(v))
	}
	return errs
}