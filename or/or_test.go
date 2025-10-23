package or

import (
	"testing"
	"time"
)

func sig(after time.Duration) <-chan interface{} {
	c := make(chan interface{})
	go func() {
		defer close(c)
		time.Sleep(after)
	}()
	return c
}

func closedChan() <-chan interface{} {
	c := make(chan interface{})
	close(c)
	return c
}

func TestOr_Basic(t *testing.T) {
	start := time.Now()

	<-Or(
		sig(2*time.Hour),
		sig(5*time.Second),
		sig(1*time.Minute),
		sig(1*time.Hour),
	)

	elapsed := time.Since(start)
	if elapsed > 6*time.Second {
		t.Fatalf("слишком медленно: %v", elapsed)
	}
}

func TestOr_EmptyInput(t *testing.T) {
	if Or() != nil {
		t.Error("ожидался nil при пустом списке каналов")
	}
}

func TestOr_SingleChannel(t *testing.T) {
	ch := sig(100 * time.Millisecond)
	start := time.Now()
	<-Or(ch)
	if time.Since(start) < 100*time.Millisecond {
		t.Error("канал закрылся слишком рано")
	}
}

func TestOr_ImmediateClose(t *testing.T) {
	ch1 := closedChan()
	ch2 := sig(1 * time.Hour)

	start := time.Now()
	<-Or(ch1, ch2)

	elapsed := time.Since(start)
	if elapsed > 100*time.Millisecond {
		t.Errorf("ожидалось мгновенное завершение, а заняло %v", elapsed)
	}
}

func TestOr_ManyChannels(t *testing.T) {
	channels := make([]<-chan interface{}, 100)
	for i := 0; i < 99; i++ {
		channels[i] = sig(time.Hour)
	}
	channels[99] = sig(50 * time.Millisecond)

	start := time.Now()
	<-Or(channels...)

	elapsed := time.Since(start)
	if elapsed > 200*time.Millisecond {
		t.Errorf("слишком долго при 100 каналах: %v", elapsed)
	}
}

func TestOr_AllLongLived(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		select {
		case <-Or(sig(time.Second*2), sig(time.Second*3)):
		case <-time.After(time.Second * 5):
			t.Error("or заблокировался")
		}
	}()
	<-done
}
