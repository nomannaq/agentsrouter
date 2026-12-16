// Package relay is the hot path: resolve the tool, pick a credential, reserve,
// forward, screen and settle. It declares the interfaces it needs and imports
// neither security nor ledger.
package relay
