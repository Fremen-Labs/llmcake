// Pure Web Audio API 8-bit chiptune synthesizer & SFX engine.
// Zero external audio assets — square/pulse lead, square harmony, triangle bass,
// and filtered white-noise percussion.

const NOTE_FREQ = {
  C3: 130.81, D3: 146.83, Eb3: 155.56, E3: 164.81, F3: 174.61, G3: 196.0, Ab3: 207.65, A3: 220.0, Bb3: 233.08, B3: 246.94,
  C4: 261.63, D4: 293.66, Eb4: 311.13, E4: 329.63, F4: 349.23, Gb4: 369.99, G4: 392.0, Ab4: 415.3, A4: 440.0, Bb4: 466.16, B4: 493.88,
  C5: 523.25, D5: 587.33, Eb5: 622.25, E5: 659.25, F5: 698.46, G5: 783.99, A5: 880.0,
}

const TRACKS = {
  lobby: {
    tempoMs: 170,
    lead: ['C5', null, 'E5', 'G5', 'E5', null, 'D5', 'C5', 'A4', null, 'C5', 'E5', 'D5', null, 'G4', null],
    harm: ['E4', null, 'G4', 'C5', 'G4', null, 'F4', 'E4', 'F4', null, 'A4', 'C5', 'B4', null, 'D4', null],
    bass: ['C3', null, 'C3', null, 'G3', null, 'G3', null, 'F3', null, 'F3', null, 'G3', null, 'G3', null],
    drum: [1, 0, 2, 0, 1, 0, 2, 0, 1, 0, 2, 0, 1, 2, 2, 0],
  },
  dungeon: {
    tempoMs: 155,
    lead: ['D4', 'F4', 'A4', null, 'Bb4', 'A4', 'G4', 'F4', 'E4', 'G4', 'Bb4', null, 'A4', 'G4', 'F4', 'E4'],
    harm: ['A3', null, 'D4', null, 'D4', null, 'C4', null, 'C4', null, 'E4', null, 'C4', null, 'A3', null],
    bass: ['D3', 'D3', null, 'D3', 'Bb3', null, 'A3', null, 'C3', 'C3', null, 'C3', 'A3', null, 'A3', null],
    drum: [1, 0, 2, 0, 1, 0, 2, 2, 1, 0, 2, 0, 1, 0, 2, 0],
  },
  boss: {
    tempoMs: 120,
    lead: ['E4', 'E4', 'G4', 'Gb4', 'E4', 'B4', 'A4', 'G4', 'E4', 'E4', 'C5', 'B4', 'A4', 'G4', 'Gb4', 'E4'],
    harm: ['B3', null, 'E4', 'Eb4', 'B3', 'G4', 'Gb4', 'E4', 'B3', null, 'A4', 'G4', 'Gb4', 'E4', 'Eb4', 'B3'],
    bass: ['E3', 'E3', 'E3', 'E3', 'C3', 'C3', 'D3', 'D3', 'E3', 'E3', 'E3', 'E3', 'B3', 'B3', 'B3', 'B3'],
    drum: [1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 1, 2, 2],
  },
  mud: {
    tempoMs: 280,
    lead: ['C4', null, null, 'Eb4', null, 'G4', null, null, 'F4', null, 'Eb4', null, 'D4', null, null, null],
    harm: ['G3', null, null, null, 'C4', null, null, null, 'Ab3', null, null, null, 'G3', null, null, null],
    bass: ['C3', null, null, null, 'C3', null, null, null, 'F3', null, null, null, 'G3', null, null, null],
    drum: [0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0],
  },
}

class ChiptuneEngine {
  constructor() {
    this.ctx = null
    this.master = null
    this.muted = false
    this.volume = 0.25
    this.currentTrack = null
    this.stepIdx = 0
    this.timer = null
    this.noiseBuffer = null
  }

  ensureContext() {
    if (typeof globalThis.window === 'undefined') return false
    const AudioCtx = globalThis.window.AudioContext || globalThis.window.webkitAudioContext
    if (!AudioCtx) return false
    if (!this.ctx) {
      this.ctx = new AudioCtx()
      this.master = this.ctx.createGain()
      this.master.gain.value = this.muted ? 0 : this.volume
      this.master.connect(this.ctx.destination)
      this.noiseBuffer = this.createNoiseBuffer()
    }
    if (this.ctx.state === 'suspended') {
      this.ctx.resume().catch(() => {})
    }
    return true
  }

  createNoiseBuffer() {
    const sampleRate = this.ctx.sampleRate
    const length = Math.floor(sampleRate * 0.2)
    const buffer = this.ctx.createBuffer(1, length, sampleRate)
    const data = buffer.getChannelData(0)
    for (let i = 0; i < length; i++) {
      data[i] = Math.random() * 2 - 1
    }
    return buffer
  }

  setMuted(muted) {
    this.muted = Boolean(muted)
    if (this.master && this.ctx) {
      this.master.gain.setTargetAtTime(this.muted ? 0 : this.volume, this.ctx.currentTime, 0.02)
    }
  }

  setVolume(vol) {
    this.volume = Math.max(0, Math.min(1, Number(vol) || 0))
    if (this.master && this.ctx && !this.muted) {
      this.master.gain.setTargetAtTime(this.volume, this.ctx.currentTime, 0.02)
    }
  }

  playTone(freq, type, duration, gainVal, startOffset = 0, slideTo = null) {
    if (this.muted || !this.ensureContext()) return
    const now = this.ctx.currentTime + startOffset
    const osc = this.ctx.createOscillator()
    const g = this.ctx.createGain()
    osc.type = type
    osc.frequency.setValueAtTime(freq, now)
    if (slideTo) {
      osc.frequency.exponentialRampToValueAtTime(Math.max(30, slideTo), now + duration)
    }
    g.gain.setValueAtTime(0.0001, now)
    g.gain.linearRampToValueAtTime(gainVal, now + 0.008)
    g.gain.exponentialRampToValueAtTime(0.0001, now + duration)
    osc.connect(g)
    g.connect(this.master)
    osc.start(now)
    osc.stop(now + duration + 0.02)
  }

  playNoise(duration, gainVal, highpass = 1200, startOffset = 0) {
    if (this.muted || !this.ensureContext() || !this.noiseBuffer) return
    const now = this.ctx.currentTime + startOffset
    const src = this.ctx.createBufferSource()
    src.buffer = this.noiseBuffer
    const filter = this.ctx.createBiquadFilter()
    filter.type = 'highpass'
    filter.frequency.setValueAtTime(highpass, now)
    const g = this.ctx.createGain()
    g.gain.setValueAtTime(gainVal, now)
    g.gain.exponentialRampToValueAtTime(0.0001, now + duration)
    src.connect(filter)
    filter.connect(g)
    g.connect(this.master)
    src.start(now)
    src.stop(now + duration + 0.01)
  }

  startTrack(name) {
    const track = TRACKS[name] ? name : 'lobby'
    if (this.currentTrack === track && this.timer) return
    this.stopTrack()
    if (!this.ensureContext()) return
    this.currentTrack = track
    this.stepIdx = 0
    const def = TRACKS[track]
    const tick = () => {
      if (this.muted || !this.ctx || this.ctx.state !== 'running') return
      const i = this.stepIdx % def.lead.length
      const lead = def.lead[i]
      const harm = def.harm[i]
      const bass = def.bass[i]
      const drum = def.drum[i]
      const dur = (def.tempoMs / 1000) * 0.85

      if (lead && NOTE_FREQ[lead]) this.playTone(NOTE_FREQ[lead], 'square', dur, 0.14)
      if (harm && NOTE_FREQ[harm]) this.playTone(NOTE_FREQ[harm], 'square', dur * 0.9, 0.07)
      if (bass && NOTE_FREQ[bass]) this.playTone(NOTE_FREQ[bass], 'triangle', dur * 1.05, 0.22)
      if (drum === 1) this.playTone(120, 'triangle', 0.07, 0.22, 0, 42)
      if (drum === 2) this.playNoise(0.05, 0.09, 2600)

      this.stepIdx++
    }
    this.timer = globalThis.setInterval(tick, def.tempoMs)
  }

  stopTrack() {
    if (this.timer) {
      globalThis.clearInterval(this.timer)
      this.timer = null
    }
    this.currentTrack = null
  }

  playSFX(name) {
    if (this.muted || !this.ensureContext()) return
    switch (name) {
      case 'cartridge_insert':
        this.playNoise(0.04, 0.18, 900, 0)
        this.playTone(261.63, 'square', 0.07, 0.18, 0.05)
        this.playTone(523.25, 'square', 0.12, 0.2, 0.12)
        break
      case 'step':
        this.playTone(150, 'triangle', 0.04, 0.12, 0, 95)
        break
      case 'swing':
        this.playNoise(0.06, 0.15, 1800, 0)
        this.playTone(340, 'square', 0.05, 0.12, 0, 140)
        break
      case 'hit':
        this.playNoise(0.07, 0.2, 700, 0)
        this.playTone(190, 'sawtooth', 0.08, 0.16, 0, 70)
        break
      case 'sweet_splat':
        this.playTone(520, 'square', 0.07, 0.16, 0, 180)
        this.playNoise(0.08, 0.14, 1400, 0.04)
        break
      case 'demon_growl':
        this.playTone(130, 'sawtooth', 0.18, 0.2, 0, 55)
        this.playNoise(0.14, 0.14, 500, 0.03)
        break
      case 'loot':
        this.playTone(523.25, 'square', 0.07, 0.18, 0)
        this.playTone(659.25, 'square', 0.07, 0.18, 0.07)
        this.playTone(783.99, 'square', 0.12, 0.2, 0.14)
        break
      case 'shrine':
        this.playTone(392.0, 'triangle', 0.09, 0.2, 0)
        this.playTone(493.88, 'triangle', 0.09, 0.2, 0.08)
        this.playTone(587.33, 'square', 0.1, 0.16, 0.16)
        this.playTone(783.99, 'square', 0.16, 0.18, 0.24)
        break
      case 'cake_burst':
        this.playNoise(0.14, 0.22, 1200, 0)
        ;[261.63, 392.0, 523.25, 783.99, 1046.5].forEach((f, idx) => {
          this.playTone(f, 'sawtooth', 0.08, 0.16, idx * 0.035)
        })
        break
      case 'award':
        ;[523.25, 659.25, 783.99, 1046.5, 1318.51].forEach((f, idx) => {
          this.playTone(f, 'square', 0.11, 0.2, idx * 0.075)
        })
        break
      case 'level_up':
        [392.0, 523.25, 659.25, 783.99, 1046.5].forEach((f, idx) => {
          this.playTone(f, 'square', 0.09, 0.18, idx * 0.07)
        })
        break
      case 'game_over':
        [392.0, 369.99, 349.23, 311.13, 261.63].forEach((f, idx) => {
          this.playTone(f, 'sawtooth', 0.16, 0.18, idx * 0.14)
        })
        break
      default:
        this.playTone(440, 'square', 0.05, 0.12)
    }
  }
}

export const chiptune = new ChiptuneEngine()
