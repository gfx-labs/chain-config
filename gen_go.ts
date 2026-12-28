import { mkdirSync, readFileSync, writeFileSync } from "node:fs";

import { format } from "@wasm-fmt/gofmt";
import ejs from "ejs";
import * as morph from "ts-morph";

import { ALL_NETWORKS } from "./src";

const formatFunc = format;

const project = new morph.Project({});

project.addSourceFilesAtPaths("src/**/*.ts");

const index = project.getSourceFile("src/spec/index.ts");

const IChainInfo = index?.getInterface("IChainInfo");
const UniswapMetadata = index?.getInterface("UniswapMetadata");
const UniswapV4Metadata = index?.getInterface("UniswapV4Metadata");
const MorphoMetadata = index?.getInterface("MorphoMetadata");
const LaunchpadMetadata = index?.getInterface("LaunchpadMetadata");
const EulerMetadata = index?.getInterface("EulerMetadata");
const CowSwapMetadata = index?.getInterface("CowSwapMetadata");
const TokenMetadata = index?.getInterface("TokenMetadata");
const OkuMetadata = index?.getInterface("OkuMetadata");
const OkuPricingMetadata = index?.getInterface("OkuPricingMetadata");
const OkuCustomOrderTypesMetadata = index?.getInterface(
	"OkuCustomOrderTypesMetadata",
);
const ChainContract = index?.getInterface("chainContract");
const BlockExplorer = index?.getInterface("blockExplorer");
const Markets = index?.getInterface("Markets");
const MarketRouters = index?.getInterface("MarketRouters");
const Bridges = index?.getInterface("Bridges");
const Oracles = index?.getInterface("Oracles");

const rootDir = `${__dirname}/dist/networks`;
mkdirSync(rootDir, { recursive: true });

const networkString = ejs.fileLoader(`${__dirname}/templates/network.ejs`);
const networksString = ejs.fileLoader(`${__dirname}/templates/networks.ejs`);

function capitalize(s: string) {
	return s[0].toUpperCase() + s.slice(1);
}

const snakeToCamel = (str: string) =>
	capitalize(
		str.replaceAll(/([-_][a-z])/g, (group) =>
			group.toUpperCase().replace("-", "").replace("_", ""),
		),
	);

const clean = (x: string) => {
	return x.replace("-", "_");
};

const toAddr = (x: string) => {
	return `common.HexToAddress("${x}")`;
};

const toHash = (x: string) => {
	return `common.HexToHash("${x}")`;
};

const getPropType = (x: morph.PropertySignature): string => {
	const type = x.getType();
	const nodeType = x.getTypeNode()?.getText();
	if (x.getName() === "externalId") {
		return "map[string]string";
	}
	if (nodeType === "ReadonlyArray<Address>") {
		return "[]common.Address";
	}
	if (nodeType === "ReadonlyArray<Hash>") {
		return "[]common.Hash";
	}
	if (type.isArray()) {
		return `[]${getTypeType(type.getArrayElementType()!)}`;
	}
	if (nodeType === "Address") {
		return "common.Address";
	}
	if (nodeType === "Hash") {
		return "common.Hash";
	}
	if (nodeType === "OpStandardBridge") {
		// A union has no generic Go rendering, see templates/opstandard.go.txt.
		return "*OpStandardBridge";
	}
	if (nodeType === "float64") {
		return "float64";
	}
	if (nodeType === "any") {
		return "interface{}";
	}
	if (type.isObject() && nodeType && nodeType.charAt(0) !== "{") {
		return snakeToCamel(nodeType);
	}
	if (type.isObject()) {
		return "map[string]interface{}";
	}
	if (x.getName() === "contracts") {
		return "map[string]ChainContract";
	}
	if (type.isNumber()) {
		return "int64";
	}
	if (type.isTemplateLiteral()) {
		return "string";
	}
	if (type.isString()) {
		return "string";
	}
	if (type.isBoolean()) {
		return "bool";
	}
	return "";
};

const getTypeType = (type: morph.Type): string => {
	if (type.isArray() && type.getArrayElementType()) {
		return `${getTypeType(type.getArrayElementType()!)}[]`;
	}
	const typeText = type.getText(
		undefined,
		morph.TypeFormatFlags.UseAliasDefinedOutsideCurrentScope,
	);
	if (typeText && typeText[0] !== "{") {
		return typeText;
	}
	if (type.isNumber()) {
		return "int64";
	}
	if (type.isTemplateLiteral()) {
		return "string";
	}
	if (type.isString()) {
		return "string";
	}
	return "any";
};

const displayProp = (x: morph.PropertySignature) => {
	return `${snakeToCamel(x.getName())} ${getPropType(x)}`;
};

const formatValue = (x: unknown, hint: string) => {
	switch (hint) {
		case "a":
		case "addr":
		case "address": {
			return toAddr(`${x}`);
		}
		case "h":
		case "hash": {
			return toHash(`${x}`);
		}
		case "s":
		case "str":
		case "string": {
			return `"${x}"`;
		}
		case "n":
		case "num": {
			return `${x}`;
		}
		default: {
			if (x === undefined) {
				return `undefined`;
			}
			return `${x}`;
		}
	}
};

const isString = (x: unknown) => {
	return typeof x === "string";
};

const isAddress = (x: unknown) => {
	return typeof x === "string" && /^0x[a-fA-F0-9]{40}$/.test(x);
};

const isHash = (x: unknown) => {
	return typeof x === "string" && /^0x[a-fA-F0-9]{64}$/.test(x);
};

const helpers = {
	formatValue,
	isString,
	isAddress,
	isHash,
	clean,
	snakeToCamel,
	toCamel: snakeToCamel,
	displayProp,
	toAddr,
	toHash,
};

const output = ejs.render(networksString.toString(), {
	h: helpers,
	chains: ALL_NETWORKS,
	helpers,
	IChainInfo,
	UniswapMetadata,
	UniswapV4Metadata,
	MorphoMetadata,
	LaunchpadMetadata,
	EulerMetadata,
	CowSwapMetadata,
	TokenMetadata,
	ChainContract,
	BlockExplorer,
	OkuMetadata,
	OkuPricingMetadata,
	OkuCustomOrderTypesMetadata,
	Markets,
	MarketRouters,
	Bridges,
	Oracles,
});

const main = async () => {
	writeFileSync(`${rootDir}/network.go`, formatFunc(output));
	writeFileSync(
		`${rootDir}/opstandard.go`,
		formatFunc(
			readFileSync(`${__dirname}/templates/opstandard.go.txt`, "utf8"),
		),
	);
	for (const chain of ALL_NETWORKS) {
		const chainName = clean(chain.internalName);
		const chainOutput = ejs.render(networkString.toString(), {
			h: helpers,
			chainName,
			helpers,
			chain,
			entries: Object.entries(chain),
		});
		writeFileSync(`${rootDir}/${chainName}.go`, formatFunc(chainOutput));
	}
};

main().catch((err) => {
	console.error(err);
	process.exit(1);
});
