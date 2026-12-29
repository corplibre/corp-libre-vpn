package uepolicy

import (
	"net"

	"github.com/corplibre/ursp"
)

// The userspace dataplane has no OS routing to program: the VPN routes of the embedding app decide
// what enters the tunnel, and the source address decides the PDU session.

func route(Established)                       {}
func offload([]ursp.Rule)                     {}
func unroute()                                {}
func QoSRoute(uint8, int, *net.IPNet, net.IP) {}
