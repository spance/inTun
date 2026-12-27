// Package tui coordinates the terminal pages and the application event loop.
// Update owns page state. Commands capture immutable inputs and return typed
// messages; only the active input layer may handle a key or paste.
package tui
