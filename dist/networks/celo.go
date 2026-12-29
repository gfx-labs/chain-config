package networks

import (
	"github.com/ethereum/go-ethereum/common"
)

var Celo Network = Network{
	ChainId: 42220,
	NativeCurrency: NativeCurrency{
		Name:     "CELO",
		Symbol:   "CELO",
		Decimals: 18,
	},
	Caip2Namespace:    "eip155",
	LogoUrl:           "https://cms.oku.trade/cdn/public/chains/celo-logo.svg",
	NativeLogoUrl:     "https://cms.oku.trade/cdn/public/natives/celo.png",
	Deprecated:        false,
	LiteChain:         true,
	SortIndex:         13,
	LaunchTime:        1737754469,
	RpcUrls:           []string{"https://forno.celo.org"},
	SafeReorgDistance: 90000,
	BlockExplorers: map[string]BlockExplorer{
		"default": {
			Url:    "https://celoscan.io",
			ApiUrl: "https://api.celoscan.io/api",
		},
	},
	DefaultPool:     common.HexToAddress("0xd88D5F9E6c10E6FebC9296A454f6C2589b1E8fAE"),
	InternalName:    "celo",
	TransactionType: "eip1559",
	InitCodeHash:    common.HexToHash("0xe34f199b19b2b4f47f68442619d555527d244f78a3297ea89325f843f87b8b54"),
	ExternalId: map[string]string{
		"zerion":    "celo",
		"debank":    "celo",
		"coingecko": "celo",
	},
	DefaultToken0: common.HexToAddress("0x471EcE3750Da237f93B8E339c536989b8978a438"),
	DefaultToken1: common.HexToAddress("0x66803fb87abd4aac3cbb3fad7c3aa01f6f3fb207"),
	BlockAid:      "",
	//TODO: TokenList:        []any{},
	Stables:          []common.Address{common.HexToAddress("0xceba9300f2b948710d2653dd7b07f33a8b32118c"), common.HexToAddress("0x48065fbbe25f71c9282ddf5e1cd6d6a887483d5e"), common.HexToAddress("0x765de816845861e75a25fca122bb6898b8b1282a"), common.HexToAddress("0x37f750b7cc259a2f741af45294f6a16572cf5cad"), common.HexToAddress("0xeb466342c4d449bc9f53a865d5cb90586f405215"), common.HexToAddress("0x617f3112bf5397d0467d315cc709ef968d9ba546")},
	StablecoinMap:    map[common.Address]struct{}{common.HexToAddress("0xceba9300f2b948710d2653dd7b07f33a8b32118c"): {}, common.HexToAddress("0x48065fbbe25f71c9282ddf5e1cd6d6a887483d5e"): {}, common.HexToAddress("0x765de816845861e75a25fca122bb6898b8b1282a"): {}, common.HexToAddress("0x37f750b7cc259a2f741af45294f6a16572cf5cad"): {}, common.HexToAddress("0xeb466342c4d449bc9f53a865d5cb90586f405215"): {}, common.HexToAddress("0x617f3112bf5397d0467d315cc709ef968d9ba546"): {}},
	Watchlist:        []common.Address{common.HexToAddress("0xd88D5F9E6c10E6FebC9296A454f6C2589b1E8fAE"), common.HexToAddress("0xE426E1305f5e6093864762Bf9d2D8B44BC211c59"), common.HexToAddress("0x5dC631aD6C26BEA1a59fBF2C2680CF3df43d249f"), common.HexToAddress("0x34757893070B0FC5de37AaF2844255fF90F7F1E0"), common.HexToAddress("0x1a810e0B6c2dd5629AFa2f0c898b9512C6F78846"), common.HexToAddress("0x7766BDC5ff15d3aCeB4D37914963aeBAcCF3de15"), common.HexToAddress("0x628Cb3a5a206956423D158009612813B64B19dab"), common.HexToAddress("0x1c8DafD358d308b880F71eDB5170B010b106Ca60"), common.HexToAddress("0xA1777e082fA1746eB78DD9C1fbB515419CF6e538"), common.HexToAddress("0xd80D28850bEBE6208433c298334392bC940B4fc7"), common.HexToAddress("0xf130F72F8190f662522774C3367E6e8814f5e219"), common.HexToAddress("0x7B9A5BC920610F54881f2F6359007957DE504862")},
	V4Watchlist:      []common.Hash{},
	BlockTimeSeconds: 1,
	Oku: OkuMetadata{
		Router:                        common.HexToAddress("0xb1f3a7B816B0681188F54dFa400991B93ADf00ed"),
		LimitOrderRegistry:            common.HexToAddress("0xcb2436774C3e191c85056d248EF4260ce5f27A9D"),
		LimitOrderRegistryDeployBlock: 29842546,

		Pricing: OkuPricingMetadata{

			Pools:            []common.Address{},
			NativeQuotePools: []ChainContract{},
		},
	},
	Uniswap: UniswapMetadata{
		DeployBlock:                5188280,
		PoolFactory:                common.HexToAddress("0xAfE208a311B21f13EF87E33A90049fC17A7acDEc"),
		Permit2:                    common.HexToAddress("0x000000000022D473030F116dDEE9F6B43aC78BA3"),
		Multicall2:                 common.HexToAddress("0x633987602DE5C4F337e3DbF265303A1080324204"),
		TickLens:                   common.HexToAddress("0x5f115D9113F88e0a0Db1b5033D90D4a9690AcD3D"),
		NonfungiblePositionManager: common.HexToAddress("0x3d79EdAaBC0EaB6F08ED885C05Fc0B014290D95A"),
		PositionsNFT:               common.HexToAddress("0x3d79EdAaBC0EaB6F08ED885C05Fc0B014290D95A"),
		PositionsNFTDeployBlock:    13916373,
		UniversalRouter:            common.HexToAddress("0x8B844f885672f333Bc0042cB669255f93a4C1E6b"),
		SwapRouter02:               common.HexToAddress("0x5615CDAb10dc425a742d643d949a7F474C01abc4"),
		NativeCurrencyName:         "CELO",
	},

	Morpho: MorphoMetadata{},
	MarketRouters: MarketRouters{
		Icecreamswap: []common.Address{common.HexToAddress("0x911a744ab8eccB504173fBCAbBD7C34648F2A773")},
		Openocean:    []common.Address{common.HexToAddress("0x6352a56caadC4F1E25CD6c75970Fa768A3304e64")},
		Rango:        []common.Address{common.HexToAddress("0x69460570c93f9DE5E2edbC3052bf10125f0Ca22d")},
		Uniswap:      []common.Address{common.HexToAddress("0x5615CDAb10dc425a742d643d949a7F474C01abc4"), common.HexToAddress("0x8B844f885672f333Bc0042cB669255f93a4C1E6b")},
	},
	Bridges: Bridges{
		OpStandard: &OpStandardBridge{
			Portal:                 common.HexToAddress("0xc5c5D157928BDBD2ACf6d0777626b6C75a9EAEDC"),
			L1StandardBridge:       common.HexToAddress("0x9C4955b92F34148dbcfDCD82e9c9eCe5CF2badfe"),
			L1CrossDomainMessenger: common.HexToAddress("0x1AC1181fc4e4F877963680587AEAa2C90D7EbB95"),
			Proposals:              OpStandardFaultProof{DisputeGameFactory: common.HexToAddress("0xFbAC162162f4009Bb007C6DeBC36B1dAC10aF683")},
		},
	},
	Token: TokenMetadata{
		WbtcAddress:   common.HexToAddress("0xbaab46e28388d2779e6e31fd00cf0e5ad95e327b"),
		NativeAddress: common.HexToAddress("0x471EcE3750Da237f93B8E339c536989b8978a438"),
	},
	Contracts: map[string]ChainContract{
		"multicall3": {
			BlockCreated: 0,
			Address:      common.HexToAddress("0xcA11bde05977b3631167028862bE2a173976CA11"),
		},
		"nftManager": {
			BlockCreated: 0,
			Address:      common.HexToAddress("0x3d79EdAaBC0EaB6F08ED885C05Fc0B014290D95A"),
		},
		"limitOrder": {
			BlockCreated: 0,
			Address:      common.HexToAddress("0xcb2436774C3e191c85056d248EF4260ce5f27A9D"),
		},
		"multicall2": {
			BlockCreated: 0,
			Address:      common.HexToAddress("0x633987602DE5C4F337e3DbF265303A1080324204"),
		},
	},
}
