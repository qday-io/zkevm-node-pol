package synchronizer

import (
	"github.com/0xPolygonHermez/zkevm-node/etherman"
	types "github.com/ethereum/go-ethereum/core/types"
	"math/big"
)

func testEtherBlockFromNumber(n int64) *etherman.EtherBlock {
	h := &types.Header{Number: big.NewInt(n)}
	b := types.NewBlock(h, nil, nil, nil, nil)
	return &etherman.EtherBlock{Block: b, BlockHash: b.Hash()}
}

func testEtherBlockNewWithHeader(h *types.Header) *etherman.EtherBlock {
	b := types.NewBlockWithHeader(h)
	return &etherman.EtherBlock{Block: b, BlockHash: b.Hash()}
}
