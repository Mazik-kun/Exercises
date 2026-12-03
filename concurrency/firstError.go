package main

func FirstError(in <-chan error) error {
	var err error
	err = nil
	for v := range in {
		if v != nil && err == nil{
			err = v
		}
	}
	return err
}