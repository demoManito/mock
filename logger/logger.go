package logger

import "log"

type MockLog struct {
	*log.Logger
}

func NewMockLog() *MockLog {
	return &MockLog{}
}

func (m *MockLog) Log(args ...any) {
	m.Print(args...)
}

func (m *MockLog) Logf(format string, args ...any) {
	m.Printf(format, args...)
}

func (m *MockLog) Error(args ...any) {

}

func (m *MockLog) Errorf(format string, args ...any) {

}

func (m *MockLog) Fatal(args ...any) {

}

func (m *MockLog) Fatalf(format string, args ...any) {

}
