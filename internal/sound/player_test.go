package sound

import (
	"bytes"
	"encoding/binary"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Model Oto's asynchronous reader and the join performed by PauseAndStopReading.
type testPlayback struct {
	reader              io.Reader
	volume              float64
	packet              chan []byte
	quit, done, stopped chan struct{}
	once                sync.Once
	finished            atomic.Bool
}

func (p *testPlayback) Play() {
	go func() {
		defer close(p.done)
		buffer := make([]byte, 513)
		n, _ := p.reader.Read(buffer)
		p.packet <- buffer[:n]
		<-p.quit
	}()
}
func (p *testPlayback) PauseAndStopReading() {
	p.once.Do(func() { close(p.quit); <-p.done; close(p.stopped) })
}
func (p *testPlayback) SetVolume(volume float64) { p.volume = volume }
func (p *testPlayback) Err() error               { return nil }
func (p *testPlayback) IsPlaying() bool {
	select {
	case <-p.stopped:
		return false
	default:
		return !p.finished.Load()
	}
}

type testOutput struct {
	beforeCreate func()
	players      chan *testPlayback
	checks       chan struct{}
	current      *testPlayback // Accessed only by the audio worker.
	overlap      atomic.Bool
}

func (o *testOutput) err() error { o.checks <- struct{}{}; return nil }
func (o *testOutput) newPlayer(r io.Reader) audioPlayback {
	if o.beforeCreate != nil {
		o.beforeCreate()
	}
	if o.current != nil {
		select {
		case <-o.current.stopped:
		default:
			o.overlap.Store(true)
		}
	}
	p := &testPlayback{reader: r, packet: make(chan []byte, 1), quit: make(chan struct{}), done: make(chan struct{}), stopped: make(chan struct{})}
	o.current = p
	o.players <- p
	return p
}
func testPlayer(t *testing.T) (*Player, *testOutput) {
	t.Helper()
	p := &Player{requests: make(chan playback, 1), stop: make(chan struct{}), done: make(chan struct{}), sounds: make(map[Name][]byte)}
	for name, cue := range cues {
		pcm, err := synthesize(cue.cue())
		if err != nil {
			t.Fatal(err)
		}
		data, err := binary.Append(nil, binary.LittleEndian, pcm)
		if err != nil {
			t.Fatal(err)
		}
		p.sounds[name] = data
	}
	o := &testOutput{players: make(chan *testPlayback, 4), checks: make(chan struct{}, 1024)}
	go func() { defer close(p.done); p.runOutput(o) }()
	t.Cleanup(p.Close)
	return p, o
}
func nextPlayback(t *testing.T, o *testOutput) (*testPlayback, []byte) {
	t.Helper()
	select {
	case player := <-o.players:
		select {
		case packet := <-player.packet:
			return player, packet
		case <-time.After(2 * time.Second):
			t.Fatal("asynchronous source read did not complete")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("playback did not start")
	}
	return nil, nil
}
func assertPlaybackStopped(t *testing.T, player *testPlayback) {
	t.Helper()
	select {
	case <-player.stopped:
	default:
		t.Fatal("retired player still reading")
	}
}

func waitAudioIdle(t *testing.T, p *Player) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		p.mu.Lock()
		busy := p.busy
		p.mu.Unlock()
		if !busy {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("audio did not become idle")
}

func TestFirstPendingSoundWins(t *testing.T) {
	p := &Player{requests: make(chan playback, 1), stop: make(chan struct{})}
	p.Play(Navigation, 30)
	p.Play(MessageError, 100)
	if got := <-p.requests; got.name != Navigation || got.volume != 30 || len(p.requests) != 0 {
		t.Fatal("incoming sound replaced the first pending cue", got)
	}
}

func TestPlayingSoundFinishesWithoutInterferenceOrDeferredCues(t *testing.T) {
	for _, first := range []Name{Navigation, Opened, MessageError} {
		t.Run(string(first), func(t *testing.T) {
			p, o := testPlayer(t)
			before := bytes.Clone(p.sounds[first])
			p.Play(first, 50)
			active, packet := nextPlayback(t, o)
			if !bytes.Equal(packet, before[:len(packet)]) || active.volume != .5 {
				t.Fatal("playback changed cached PCM or master volume")
			}
			for _, incoming := range []Name{MessageError, MessageWarning, Opened, Click, Navigation, first} {
				p.Play(incoming, 100)
			}
			if len(p.requests) != 0 || len(o.players) != 0 {
				t.Fatal("busy requests queued or started another player")
			}
			select {
			case <-active.stopped:
				t.Fatal("incoming sound interrupted playback")
			default:
			}
			rest, err := io.ReadAll(active.reader)
			if err != nil || !bytes.Equal(append(bytes.Clone(packet), rest...), before) {
				t.Fatal("incoming sound shortened or faded the original cue", err)
			}
			active.finished.Store(true)
			waitAudioIdle(t, p)
			if len(o.players) != 0 {
				t.Fatal("a rejected cue played after completion")
			}
			assertPlaybackStopped(t, active)
			p.Play(Closed, 80)
			next, _ := nextPlayback(t, o)
			if next.volume != float64(masterGain(80)) || o.overlap.Load() {
				t.Fatal("new idle playback overlapped or lost its volume")
			}
			p.Close()
			assertPlaybackStopped(t, next)
			if !bytes.Equal(before, p.sounds[first]) {
				t.Fatal("cached PCM changed")
			}
		})
	}
}

func TestStalledBackendDoesNotBlockPlayOrStop(t *testing.T) {
	p, o := testPlayer(t)
	entered, release := make(chan struct{}), make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()
	o.beforeCreate = sync.OnceFunc(func() {
		close(entered)
		<-release
	})
	p.Play(Opened, 50)
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("backend did not start")
	}

	submitted := make(chan struct{})
	go func() {
		p.Play(Click, 50)
		p.Stop()
		p.Play(MessageError, 50)
		close(submitted)
	}()
	select {
	case <-submitted:
	case <-time.After(2 * time.Second):
		t.Fatal("UI requests waited for the backend")
	}
	unblock()
	active, _ := nextPlayback(t, o)
	waitAudioIdle(t, p)
	assertPlaybackStopped(t, active)
	if len(o.players) != 0 {
		t.Fatal("busy requests played after the stall")
	}
	p.Play(Navigation, 50)
	nextPlayback(t, o)
}

func TestConcurrentRequestsAdmitOnlyOneCue(t *testing.T) {
	p := &Player{requests: make(chan playback, 1), stop: make(chan struct{})}
	var submissions sync.WaitGroup
	for range 100 {
		submissions.Go(func() { p.Play(Click, 50) })
	}
	submissions.Wait()
	if len(p.requests) != 1 {
		t.Fatal("concurrent requests accumulated or were all lost")
	}
}

func TestStopInterruptsAudioOnlyWhenExplicitlyRequested(t *testing.T) {
	p, o := testPlayer(t)
	p.Play(Opened, 50)
	active, _ := nextPlayback(t, o)
	p.Stop()
	waitAudioIdle(t, p)
	assertPlaybackStopped(t, active)
	p.Play(Navigation, 30)
	next, _ := nextPlayback(t, o)
	p.Close()
	p.Close()
	assertPlaybackStopped(t, next)
	p.Play(MessageError, 100)
	if len(o.players) != 0 || len(p.requests) != 0 {
		t.Fatal("closed player accepted audio")
	}
}

func TestStopDropsPendingSound(t *testing.T) {
	p := &Player{requests: make(chan playback, 1), stop: make(chan struct{})}
	p.Play(Opened, 50)
	p.Stop()
	if got := <-p.requests; !got.reset || got.name != "" || len(p.requests) != 0 {
		t.Fatal("Stop retained pending playback", got)
	}
}

func TestInvalidAndMutedRequestsDoNotReservePlayback(t *testing.T) {
	p := &Player{requests: make(chan playback, 1), stop: make(chan struct{})}
	p.Play("unknown", 100)
	p.Play(MessageError, 0)
	p.Play(MessageError, -1)
	p.Play(Click, 40)
	if got := <-p.requests; got.name != Click {
		t.Fatal("invalid request reserved playback", got)
	}
}
