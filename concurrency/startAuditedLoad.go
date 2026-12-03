package main

type LoadReport struct { Value int; Loaded bool; LoadErr, AuditErr error }

func StartAuditedLoad(load func() (int, error), audit func(int) error) <-chan LoadReport{
	ch := make(chan LoadReport, 1)

	go func(){
		i, e := load()
		if e == nil{
			ch <- LoadReport{Value: i, Loaded: true, AuditErr: audit(i)}
		}else{
			ch <- LoadReport{Value: 0, Loaded: false, LoadErr: e}
		}
		close(ch)
	}()

	return ch
}