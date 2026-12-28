package networks

import (
	"github.com/ethereum/go-ethereum/common"
)

// OpStandardBridge is a chain's canonical OP Stack bridge. The addresses are
// the contracts on Ethereum. The L2 side uses the standard predeploys.
type OpStandardBridge struct {
	Portal                 common.Address
	L1StandardBridge       common.Address
	L1CrossDomainMessenger common.Address
	// Proposals is where the L2 state proposals that withdrawals are proven
	// against are published.
	Proposals OpStandardProposals
}

// OpStandardProposals is either OpStandardFaultProof or OpStandardLegacyOracle.
type OpStandardProposals interface {
	isOpStandardProposals()
}

// OpStandardFaultProof publishes proposals as dispute games.
type OpStandardFaultProof struct {
	DisputeGameFactory common.Address
}

// OpStandardLegacyOracle publishes proposals to an L2OutputOracle.
type OpStandardLegacyOracle struct {
	L2OutputOracle common.Address
}

func (OpStandardFaultProof) isOpStandardProposals()   {}
func (OpStandardLegacyOracle) isOpStandardProposals() {}
