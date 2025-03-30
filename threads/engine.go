package threads

type Engine struct {
	Thread
}

func (that *Engine) Close() {
	that.Thread.Terminate()
}
