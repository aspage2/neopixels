import { Color } from "./colorutils";

export class Solid {
	constructor(color) {
		this.color = color;
	}
	getPattern() {
		return {
			type: "SOLID",
			data: {color: this.color.rgb()}
		};
	}
	fingerprint() {
		return `SOLID|${this.color.rgb().join("|")}`
	}
	static fromArr(rgb) {
		return new Solid(Color.fromArr(rgb));
	}
}

export class Sequence {
	constructor(colors) {
		this.colors = colors;
	}
	getPattern() {
		return {
			type: "SEQUENCE",
			data: {
				colors: this.colors.map(c => c.rgb()),
			}
		};
	}
	fingerprint() {
		return `SEQUENCE|${this.colors.flatMap(c => c.rgb()).join("|")}`;
	}
	static fromArrs(rgbs) {
		return new Sequence(rgbs.map(Color.fromArr));
	}
}

export function parsePattern({type, data}) {
	switch (type) {
	case "SEQUENCE":
			return Sequence.fromArrs(data.colors);
	case "SOLID":
			return Solid.fromArr(data.color);
	}
}

