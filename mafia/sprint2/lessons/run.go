package lessons

// Run запускает примеры из уроков про горутины и каналы.
func Run() {
	Goroutine()
	waitGroupExample()
	channelExample()
	bufferedChannelExample()
	CloseChannelExample()
	RangeChannelExample()
	DirectionChannelExample()
	DoneChannelExample()
	BufferedChannelExample()
	WorkerPoolExample()
}
