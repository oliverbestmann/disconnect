package main

import "time"

type Speaker int

const (
	You Speaker = iota
	Them
	System // centered grey status text (delivered / read / disconnected)
)

// Beat is one step in the conversation.
//
//   - Tap beats wait for the player to tap before they appear (these are YOU
//     sending a message).
//   - Auto beats appear on their own after Delay (THEM replying, or a system
//     status). Delay is also how we build the dread of waiting.
//   - Silent beats consume the moment but show nothing: a tap that sends
//     nothing, or "they were typing... then stopped".
type Beat struct {
	Speaker Speaker
	Text    string
	Decay   float64       // 0..1 visual greying toward silence
	Tap     bool          // wait for the player's tap to reveal
	Delay   time.Duration // for auto beats: wait before revealing
	Silent  bool          // reveal nothing (consumed silence)
	Big     bool          // larger type (the final word)
	Clear   bool          // fade the screen empty before this beat
}

// clear marks a beat as an act boundary: the screen fades empty before it.
func clear(b Beat) Beat {
	b.Clear = true
	return b
}

func you(text string, decay float64) Beat {
	return Beat{Speaker: You, Text: text, Decay: decay, Tap: true}
}

func them(text string, decay float64, delay time.Duration) Beat {
	return Beat{Speaker: Them, Text: text, Decay: decay, Delay: delay}
}

func sys(text string, delay time.Duration, big bool) Beat {
	return Beat{Speaker: System, Text: text, Decay: 1, Delay: delay, Big: big}
}

const (
	quick = 700 * time.Millisecond
	soft  = 1000 * time.Millisecond
	slow  = 1600 * time.Millisecond
	ache  = 2400 * time.Millisecond
	void  = 3400 * time.Millisecond
)

// script is the whole story as data. Tune pacing here without touching code.
var script = []Beat{
	// --- Act 1: easy familiarity -------------------------------------------
	you("hey", 0),
	them("hey :)", 0, quick),
	you("you up?", 0),
	them("always", 0, quick),
	you("couldn't sleep", 0),
	them("the 3am club again", 0, soft),
	you("lol", 0),
	you("our worst tradition", 0),
	them("my favorite one", 0, soft),

	// --- Act 2: shared history ---------------------------------------------
	clear(you("remember the lighthouse?", 0)),
	them("you got us so lost", 0, soft),
	you("we found it though", 0),
	them("we always did", 0, soft),
	you("back then", 0),
	them("yeah", 0, soft),
	them("back then", 0, slow), // the echo, after a pause

	// --- Act 2.5: present tenderness (the warmest point) -------------------
	clear(you("it's quiet here without you", 0)),
	them("tell me about your day", 0, soft),
	you("it was nothing", 0),
	them("tell me anyway", 0, quick),
	you("burnt the coffee again", 0),
	them("of course you did", 0, quick),
	you("you'd have laughed", 0),
	them("I'm laughing now", 0, soft),
	you("I can hear it", 0),
	them("I wish you were here", 0, slow), // warm pause
	you("me too", 0),

	// --- Act 3: the crack --------------------------------------------------
	clear(you("I miss this", 0)),
	them("miss you", 0, soft),
	you("do you?", 0),
	them("...yeah", 0.05, slow),
	you("then why'd you stop calling", 0),
	them("it got hard", 0.08, ache), // longer pause
	you("everything's hard", 0),
	you("we used to be brave together", 0),
	them("we were", 0.1, slow), // the past tense lands

	// --- Act 4: trying to hold on (decay begins) ---------------------------
	clear(you("can we fix this", 0.05)),
	them("I want to", 0.15, slow),
	you("so let's", 0.05),
	them("okay", 0.12, soft),
	you("yeah?", 0.12),                         // hope spikes
	{Speaker: Them, Silent: true, Delay: ache}, // they start to type... then stop
	them("it's not that simple", 0.3, slow),
	you("don't do that", 0.1),
	you("talk to me", 0.1),
	them("I'm tired", 0.4, ache),
	you("tired of me?", 0.15),
	them("tired of losing you slowly", 0.5, void),

	// --- Act 5: fraying -----------------------------------------------------
	clear(you("sorry", 0.2)),
	you("I didn't mean it", 0.25),
	them("I know", 0.55, ache),
	you("are you still there?", 0.3),
	them("here", 0.6, void),
	you("say something", 0.45),
	them("I can't", 0.7, void),

	// --- Act 6: the disconnect ---------------------------------------------
	clear(you("please", 0.3)),
	{Speaker: Them, Silent: true, Delay: void}, // they start typing... then nothing
	you("don't go", 0.45),
	you("stay", 0.6),
	sys("delivered", slow, false),
	sys("read", ache, false),
	{Speaker: You, Silent: true, Tap: true}, // a tap that sends nothing

	// the lighthouse, returning in their fading voice
	clear(them("we always found our way back", 0.72, slow)),
	you("not this time", 0.6), // your last words, into nothing

	// --- Final beat --------------------------------------------------------
	clear(sys("disconnected", void, false)),
}
