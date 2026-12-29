package networks

import (
	"github.com/ethereum/go-ethereum/common"
)

var Base Network = Network{
	ChainId: 8453,
	NativeCurrency: NativeCurrency{
		Name:     "Ether",
		Symbol:   "ETH",
		Decimals: 18,
	},
	Caip2Namespace:    "eip155",
	LogoUrl:           "https://cms.oku.trade/cdn/public/chains/base-logo.svg",
	NativeLogoUrl:     "https://cms.oku.trade/cdn/public/natives/eth.png",
	Deprecated:        false,
	LiteChain:         true,
	SortIndex:         2,
	LaunchTime:        1707321600,
	RpcUrls:           []string{"https://mainnet.base.org"},
	SafeReorgDistance: 90000,
	BlockExplorers: map[string]BlockExplorer{
		"default": {
			Url:    "https://basescan.org",
			ApiUrl: "https://api.basescan.org/api",
		},
	},
	DefaultPool:     common.HexToAddress("0xd0b53d9277642d899df5c87a3966a349a798f224"),
	InternalName:    "base",
	TransactionType: "eip1559",
	InitCodeHash:    common.HexToHash("0xe34f199b19b2b4f47f68442619d555527d244f78a3297ea89325f843f87b8b54"),
	ExternalId: map[string]string{
		"zerion":    "base",
		"debank":    "base",
		"cowswap":   "base",
		"tenderly":  "true",
		"coingecko": "base",
	},
	DefaultToken0: common.HexToAddress("0x4200000000000000000000000000000000000006"),
	DefaultToken1: common.HexToAddress("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913"),
	BlockAid:      "base",
	//TODO: TokenList:        []any{},
	Stables:          []common.Address{common.HexToAddress("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913"), common.HexToAddress("0xd9aaec86b65d86f6a7b5b1b0c42ffa531710b6ca"), common.HexToAddress("0x50c5725949a6f0c72e6c4a641f24049a917db0cb"), common.HexToAddress("0xfde4C96c8593536E31F229EA8f37b2ADa2699bb2")},
	StablecoinMap:    map[common.Address]struct{}{common.HexToAddress("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913"): {}, common.HexToAddress("0xd9aaec86b65d86f6a7b5b1b0c42ffa531710b6ca"): {}, common.HexToAddress("0x50c5725949a6f0c72e6c4a641f24049a917db0cb"): {}, common.HexToAddress("0xfde4C96c8593536E31F229EA8f37b2ADa2699bb2"): {}},
	Watchlist:        []common.Address{common.HexToAddress("0x4c36388be6f416a29c8d8eee81c771ce6be14b18"), common.HexToAddress("0x06959273e9a65433de71f5a452d529544e07ddd0"), common.HexToAddress("0xc9034c3e7f58003e6ae0c8438e7c8f4598d5acaa"), common.HexToAddress("0xd0b53d9277642d899df5c87a3966a349a798f224"), common.HexToAddress("0x48413707b70355597404018e7c603b261fcadf3f"), common.HexToAddress("0x4b0aaf3ebb163dd45f663b38b6d93f6093ebc2d3"), common.HexToAddress("0x0d5959a52e7004b601f0be70618d01ac3cdce976"), common.HexToAddress("0x10648ba41b8565907cfa1496765fa4d95390aa0d"), common.HexToAddress("0x22f9623817f152148b4e080e98af66fbe9c5adf8"), common.HexToAddress("0xae2ce200bdb67c472030b31f602f0756c9aeb61c"), common.HexToAddress("0xd5638bf58e2762fa40bd753490f693cbb1986709"), common.HexToAddress("0x018046b1d182f7c0978c07610e1173c8e11913fd"), common.HexToAddress("0x24e1cbd6fed006ceed9af0dce688acc7951d57a9"), common.HexToAddress("0x97a25cc2793f0ffa90e1667cf7b3c1f130737189"), common.HexToAddress("0xfcc89a1f250d76de198767d33e1ca9138a7fb54b"), common.HexToAddress("0x3bc5180d5439b500f381f9a46f15dd6608101671"), common.HexToAddress("0xa555149210075702a734968f338d5e1cbd509354"), common.HexToAddress("0x5197195ac878741b192f84ff6d7da5a85b9e634b"), common.HexToAddress("0xe745a591970e0fa981204cf525e170a2b9e4fb93"), common.HexToAddress("0x7e904aaf3439402eb21958fe090bd852d5e882cf")},
	V4Watchlist:      []common.Hash{},
	BlockTimeSeconds: 2,
	Oku: OkuMetadata{
		Router:                        common.HexToAddress("0xb1f3a7B816B0681188F54dFa400991B93ADf00ed"),
		LimitOrderRegistry:            common.HexToAddress("0xff8b754c64e9a8473bd6e1118d0eac67f0a8ae27"),
		LimitOrderRegistryDeployBlock: 7644835,

		Pricing: OkuPricingMetadata{
			NativeWrappedToken: common.HexToAddress("0x4200000000000000000000000000000000000006"),
			NativeWrappedName:  "WETH",
			Pools:              []common.Address{},
			NativeQuotePools:   []ChainContract{},
		},
	},
	Uniswap: UniswapMetadata{
		DeployBlock:                1371680,
		PoolFactory:                common.HexToAddress("0x33128a8fC17869897dcE68Ed026d694621f6FDfD"),
		Multicall2:                 common.HexToAddress("0x41A513463248971B41C0580726CF4D425c071732"),
		TickLens:                   common.HexToAddress("0x0CdeE061c75D43c82520eD998C23ac2991c9ac6d"),
		NonfungiblePositionManager: common.HexToAddress("0x03a520b32C04BF3bEEf7BEb72E919cf822Ed34f1"),
		PositionsNFT:               common.HexToAddress("0x03a520b32C04BF3bEEf7BEb72E919cf822Ed34f1"),
		PositionsNFTDeployBlock:    1371714,
		UniversalRouter:            common.HexToAddress("0xFdf682F51FE81Aa4898F0AE2163d8A55c127fbC7"),
		WrappedNativeAddress:       common.HexToAddress("0x4200000000000000000000000000000000000006"),
		WrappedNativeSymbol:        "WETH",
		WrappedNativeName:          "Wrapped Ether",
		WrappedNativeDecimals:      18,
		NativeCurrencyName:         "ETH",
	},

	Morpho: MorphoMetadata{
		DeployBlock:     13977148,
		Morpho:          common.HexToAddress("0xBBBBBbbBBb9cC5e90e3b3Af64bdAF62C37EEFFCb"),
		MmFactory10:     common.HexToAddress("0xa9c3d3a366466fa809d1ae982fb2c46e5fc41101"),
		MmFactory11:     common.HexToAddress("0xFf62A7c278C62eD665133147129245053Bbf5918"),
		Bundler3:        common.HexToAddress("0x6BFd8137e702540E7A42B74178A4a49Ba43920C4"),
		GeneralAdapter1: common.HexToAddress("0xb98c948CFA24072e58935BC004a8A7b376AE746A"),
		PublicAllocator: common.HexToAddress("0xA090dD1a701408Df1d4d0B85b716c87565f90467"),
	},
	Euler: EulerMetadata{
		Evc:           common.HexToAddress("0x5301c7dD20bD945D2013b48ed0DEE3A284ca8989"),
		EVaultFactory: common.HexToAddress("0x7F321498A801A191a93C840750ed637149dDf8D0"),
	},
	MarketRouters: MarketRouters{
		Binance:       []common.Address{common.HexToAddress("0xB44446b0c8E56988c34f7Ff73Ae904982b5FdDA5")},
		Bitget:        []common.Address{common.HexToAddress("0xBc1D9760bd6ca468CA9fB5Ff2CFbEAC35d86c973")},
		Enso:          []common.Address{common.HexToAddress("0xF75584eF6673aD213a685a1B58Cc0330B8eA22Cf")},
		Fabric:        []common.Address{common.HexToAddress("0x7C137a37742437d2212B7bd873ed135b5C4c61da")},
		Fynd:          []common.Address{common.HexToAddress("0x9bA632d83e9eF57571256Cf4cc951b8aF1158e9C"), common.HexToAddress("0xAbA5B53b03eAfaD1C5fc8BD5Fc765fC85Bb3de67")},
		Icecreamswap:  []common.Address{common.HexToAddress("0xC87De04e2EC1F4282dFF2933A2D58199f688fC3d")},
		Kyberswap:     []common.Address{common.HexToAddress("0x6131B5fae19EA4f9D964eAc0408E4408b66337b5")},
		Native:        []common.Address{common.HexToAddress("0xaEC634d949df14Be76dC317504C7b9a6a8A5f576")},
		Odos:          []common.Address{common.HexToAddress("0x19cEeAd7105607Cd444F5ad10dd51356436095a1"), common.HexToAddress("0x0d05a7d3448512b78fa8a9e46c4872c88c4a0d05")},
		Okx:           []common.Address{common.HexToAddress("0xC8F6b8Ba0DC0f175B568B99440B0867F69A29265"), common.HexToAddress("0x57df6092665eb6058DE53939612413ff4B09114E"), common.HexToAddress("0x67d03631FE51B741C0C00c4E16eb662AC84381df"), common.HexToAddress("0x77449Ff075C0A385796Da0762BCB46fd5cc884c6")},
		Oneinch:       []common.Address{common.HexToAddress("0x111111125421ca6dc452d289314280a0f8842a65")},
		Openocean:     []common.Address{common.HexToAddress("0x6352a56caadC4F1E25CD6c75970Fa768A3304e64")},
		Paraswap:      []common.Address{common.HexToAddress("0x6A000F20005980200259B80c5102003040001068")},
		Propellerswap: []common.Address{common.HexToAddress("0xea3207778e39EB02D72C9D3c4Eac7E224ac5d369")},
		Rango:         []common.Address{common.HexToAddress("0x69460570c93f9DE5E2edbC3052bf10125f0Ca22d")},
		Threeroute:    []common.Address{common.HexToAddress("0x333333333c306C76f341028122ae7c90A334D176")},
		Uniswap:       []common.Address{common.HexToAddress("0x2626664c2603336E57B271c5C0b26F421741e481"), common.HexToAddress("0x3fC91A3afd70395Cd496C647d5a6CC9D4B2b7FAD"), common.HexToAddress("0xFdf682F51FE81Aa4898F0AE2163d8A55c127fbC7")},
		Unizen:        []common.Address{common.HexToAddress("0xef58b643240178c2bc37681f8d4e50d7ec37ee22")},
		Zeroex:        []common.Address{common.HexToAddress("0x0000000000001fF3684f28c67538d4D072C22734"), common.HexToAddress("0x7747F8D2a76BD6345Cc29622a946A929647F2359")},
	},
	Bridges: Bridges{
		OpStandard: &OpStandardBridge{
			Portal:                 common.HexToAddress("0x49048044D57e1C92A77f79988d21Fa8fAF74E97e"),
			L1StandardBridge:       common.HexToAddress("0x3154Cf16ccdb4C6d922629664174b904d80F2C35"),
			L1CrossDomainMessenger: common.HexToAddress("0x866E82a600A1414e583f7F13623F1aC5d58b0Afa"),
			Proposals:              OpStandardFaultProof{DisputeGameFactory: common.HexToAddress("0x43edB88C4B80fDD2AdFF2412A7BebF9dF42cB40e")},
		},
	},
	Cowswap: CowSwapMetadata{
		Settlement:   common.HexToAddress("0x9008D19f58AAbD9eD0D60971565AA8510560ab41"),
		VaultRelayer: common.HexToAddress("0xC92E8bdf79f0507f65a392b0ab4667716BFE0110"),
	},
	Token: TokenMetadata{
		UsdcAddress: common.HexToAddress("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913"),
	},
	Contracts: map[string]ChainContract{
		"gasPriceOracle": {
			BlockCreated: 0,
			Address:      common.HexToAddress("0x420000000000000000000000000000000000000F"),
		},
		"l1Block": {
			BlockCreated: 0,
			Address:      common.HexToAddress("0x4200000000000000000000000000000000000015"),
		},
		"l2CrossDomainMessenger": {
			BlockCreated: 0,
			Address:      common.HexToAddress("0x4200000000000000000000000000000000000007"),
		},
		"l2Erc721Bridge": {
			BlockCreated: 0,
			Address:      common.HexToAddress("0x4200000000000000000000000000000000000014"),
		},
		"l2StandardBridge": {
			BlockCreated: 0,
			Address:      common.HexToAddress("0x4200000000000000000000000000000000000010"),
		},
		"l2ToL1MessagePasser": {
			BlockCreated: 0,
			Address:      common.HexToAddress("0x4200000000000000000000000000000000000016"),
		},
		"multicall3": {
			BlockCreated: 0,
			Address:      common.HexToAddress("0xcA11bde05977b3631167028862bE2a173976CA11"),
		},
		"nftManager": {
			BlockCreated: 0,
			Address:      common.HexToAddress("0x03a520b32C04BF3bEEf7BEb72E919cf822Ed34f1"),
		},
		"weth9": {
			BlockCreated: 0,
			Address:      common.HexToAddress("0x4200000000000000000000000000000000000006"),
		},
		"limitOrder": {
			BlockCreated: 0,
			Address:      common.HexToAddress("0xff8b754c64e9a8473bd6e1118d0eac67f0a8ae27"),
		},
		"multicall2": {
			BlockCreated: 0,
			Address:      common.HexToAddress("0x41A513463248971B41C0580726CF4D425c071732"),
		},
		"metrom": {
			BlockCreated: 20622498,
			Address:      common.HexToAddress("0xD1D3Cf05Ef211C71056f0aF1a7FD1DF989E109c3"),
		},
	},
}
