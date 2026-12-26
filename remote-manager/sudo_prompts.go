// sudo_prompts.go — the prompt catalogue for sudo detection (v14.65.0).
//
// Different operating systems ask for credentials with different text. The
// catalogue lists what each OS family prompts with; the terminal output pump
// scans its output against it and supplies the connection's stored sudo
// password only when the text belongs to the OS family the connection
// declared. A prompt from some other system — or a prompt on a connection
// whose OS was not declared — never gets an answer, so nobody is falsely
// prompted for credentials.

package main

import "bytes"

// sudoPromptKind tells what a matched rule means.
type sudoPromptKind int

const (
	// sudoPromptPassword is a prompt waiting for a password: safe to answer
	// with the connection's stored credentials (sudo and pkexec turn terminal
	// echo off while they read, so the answer is not echoed back).
	sudoPromptPassword sudoPromptKind = iota
	// sudoPromptRootNeeded is an error saying root is required: nothing is
	// reading a password, so a credential is never injected for it — it only
	// tells the user why a command failed.
	sudoPromptRootNeeded
)

// sudoPromptRule is one catalogue entry. needle is text as bytes, prepared in
// init so the pump's scan allocates nothing per output chunk.
type sudoPromptRule struct {
	os     string // OS family the text belongs to ("" = any Unix family)
	kind   sudoPromptKind
	text   string // the prompt text, for documentation
	needle []byte // text as bytes
}

// sudoPromptRules — what each OS family prompts with.
//
// Password prompts use unambiguous sudo / pkexec wording, so a match is
// certain. A bare "Password:" is deliberately not in the list: too many
// programs ask for it and we must never answer the wrong one.
var sudoPromptRules = []sudoPromptRule{
	// Password prompts. sudo on Linux, macOS and FreeBSD all use this wording.
	{os: "", kind: sudoPromptPassword, text: "[sudo] password for"},
	// pkexec / polkit on Linux shows an authentication banner.
	{os: "linux", kind: sudoPromptPassword, text: "==== AUTHENTICATING FOR"},
	// Root-needed errors: the command failed because it needs root and nothing
	// asked for a password (sudo -n, or a plain root-only command).
	{os: "", kind: sudoPromptRootNeeded, text: "you cannot perform this operation unless you are root"},
	{os: "", kind: sudoPromptRootNeeded, text: "root access require"},
	{os: "", kind: sudoPromptRootNeeded, text: "need sudo"},
	{os: "", kind: sudoPromptRootNeeded, text: "must be root"},
	// sudo -n failing on Linux (a password is needed but none was given).
	{os: "linux", kind: sudoPromptRootNeeded, text: "sudo: a password is required"},
}

// init prepares the needles once.
func init() {
	for i := range sudoPromptRules {
		sudoPromptRules[i].needle = []byte(sudoPromptRules[i].text)
	}
}

// sudoScanCarry is how many output bytes the terminal pump keeps between
// reads, so a prompt split across two reads is still recognised. The longest
// catalogue text is 53 bytes; 64 leaves room for a split plus context.
const sudoScanCarry = 64

// sudoPromptScan checks output text against the rules of one OS family. It
// reports whether an unambiguous password prompt matched (safe to answer with
// the stored credentials) and whether a root-needed error matched.
//
// The check is strict: an empty or "windows" OS family matches nothing (sudo
// does not exist there and an undeclared OS cannot be verified), and a rule
// that names an OS family only matches that exact family. A connection that
// declared "linux" is never answered for a "darwin" prompt, and vice versa.
func sudoPromptScan(osHint string, text []byte) (passwordPrompt bool, rootNeeded bool) {
	if osHint == "" || osHint == "windows" {
		return false, false
	}
	for i := range sudoPromptRules {
		r := &sudoPromptRules[i]
		if !bytes.Contains(text, r.needle) {
			continue
		}
		if r.os != "" && r.os != osHint {
			continue // the text belongs to a different OS family than the connection declared
		}
		switch r.kind {
		case sudoPromptPassword:
			passwordPrompt = true
		case sudoPromptRootNeeded:
			rootNeeded = true
		}
	}
	return
}
