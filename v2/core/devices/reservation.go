package devices

// WriteReservation 的栅栏来自持久预约版本，完成函数只关闭同一次预约。
type WriteReservation struct {
	Fence  int64
	Finish func(bool) error
}
