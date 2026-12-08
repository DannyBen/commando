package sound

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"sync"
	"time"

	"github.com/dannyben/commando/internal/diagnostics"
)

type playback struct {
	name   Name
	volume float64
	reset  bool
}

// Player lets each cue finish. Requests received while a cue is pending or
// playing are discarded; there is no replacement, priority or playback queue.
// Only explicit Stop (mute) and Close interrupt audio.
type Player struct {
	requests chan playback
	stop     chan struct{}
	done     chan struct{}
	once     sync.Once
	mu       sync.Mutex // Protect admission while the worker owns playback.
	busy     bool
	sounds   map[Name][]byte
}

func NewPlayer() *Player {
	p := &Player{requests: make(chan playback, 1), stop: make(chan struct{}), done: make(chan struct{}), sounds: make(map[Name][]byte)}
	for name, cue := range cues {
		pcm, err := synthesize(cue.cue())
		if err != nil {
			panic(string(name) + ": " + err.Error())
		}
		data, err := binary.Append(nil, binary.LittleEndian, pcm)
		if err != nil {
			panic(string(name) + ": " + err.Error())
		}
		p.sounds[name] = data
	}
	go p.run()
	return p
}

func (p *Player) Play(name Name, volume float64) {
	if Allows(name, All) && masterGain(volume) > 0 {
		p.submit(playback{name: name, volume: volume})
	}
}

// Stop drops pending audio and interrupts the current cue on the worker.
func (p *Player) Stop() { p.submit(playback{reset: true}) }

func (p *Player) submit(request playback) {
	p.mu.Lock()
	defer p.mu.Unlock()
	select {
	case <-p.stop:
		return
	case <-p.done:
		return
	default:
	}
	if request.reset {
		select {
		case <-p.requests:
		default:
		}
	} else if p.busy {
		diagnostics.Record(diagnostics.Feedback, 0, "SoundSkipped", map[string]any{"cue": request.name, "reason": "busy"})
		return
	}
	p.busy = true // Reserve playback before the worker receives the request.
	select {
	case p.requests <- request:
	default:
	}
}

func (p *Player) Close() {
	p.once.Do(func() { close(p.stop) })
	<-p.done
}

// The worker controls Oto players; Oto owns device scheduling.
func (p *Player) run() {
	defer close(p.done)
	context, ready, err := sharedOutput()
	if err != nil {
		traceAudioError(err)
		return
	}
	select {
	case <-p.stop:
		return
	case <-ready:
	}
	if err := context.Err(); err != nil {
		traceAudioError(err)
		return
	}
	diagnostics.Record(diagnostics.Feedback, 0, "AudioOpened", map[string]any{"backend": "Oto", "sample_rate": sampleRate, "channels": 1})
	p.runOutput(otoOutput{context})
}

type audioPlayback interface {
	Play()
	IsPlaying() bool
	PauseAndStopReading()
	SetVolume(float64)
	Err() error
}

type audioOutput interface {
	newPlayer(io.Reader) audioPlayback
	err() error
}

func (p *Player) runOutput(output audioOutput) {
	var active audioPlayback
	// IsPlaying includes the backend's buffered audio. Check completion without
	// blocking the UI or guessing from the source's duration.
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	var completion <-chan time.Time
	retire := func() {
		if active != nil {
			active.PauseAndStopReading()
			traceAudioError(active.Err())
			active = nil
		}
		completion = nil
	}
	defer func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		retire()
		p.busy = false
	}()
	for {
		select {
		case <-p.stop:
			return
		case <-completion:
			p.mu.Lock()
			if !active.IsPlaying() {
				retire()
				if len(p.requests) == 0 {
					p.busy = false
				}
			}
			p.mu.Unlock()
		case request := <-p.requests:
			if err := output.err(); err != nil {
				traceAudioError(err)
				return
			}
			p.mu.Lock()
			if request.reset {
				retire()
				if len(p.requests) == 0 {
					p.busy = false
				}
			} else {
				active = output.newPlayer(bytes.NewReader(p.sounds[request.name]))
				active.SetVolume(float64(masterGain(request.volume)))
				active.Play()
				completion = ticker.C
				diagnostics.Record(diagnostics.Feedback, 0, "SoundStarted", map[string]any{"cue": request.name})
			}
			p.mu.Unlock()
		}
	}
}

func masterGain(volume float64) float32 {
	if !finite(volume) || volume <= 0 {
		return 0
	}
	return float32(math.Min(volume, 100) / 100)
}

func traceAudioError(err error) {
	if err != nil {
		diagnostics.Record(diagnostics.Feedback, 0, "AudioFailed", map[string]any{"error": err.Error()})
	}
}
