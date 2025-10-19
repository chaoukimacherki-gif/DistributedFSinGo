package p2p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewTCPTransport(t *testing.T) {
	listenAddr := "4000"
	transport := NewTCPTransport(listenAddr)
	assert.Equal(t, transport.listenAddress, listenAddr)
	assert.Nil(t, transport.ListenAndAccept())

}
