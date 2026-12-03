package main

func StartResource(acquire func() (int, error), use, release func(int) error) <-chan error {
	errCh := make(chan error, 1)

	go func() {
		defer close(errCh)

		v, err := acquire()
		if err != nil {
			errCh <- err
			return
		}

		errUse := use(v)
		errRelease := release(v)
		if errUse != nil {
			errCh <- errUse
		} else if errRelease != nil {
			errCh <- errRelease
		} else {
			errCh <- nil
		}
	}()

	return errCh
}