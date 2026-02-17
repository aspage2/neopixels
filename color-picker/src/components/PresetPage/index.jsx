
import "./PresetPage.css";

import { Solid, Sequence, parsePattern } from "../../pattern";
import { PresetButton } from "../PresetButton";
import { setStatus } from "../../api";
import { useEffect, useRef, useState } from "react";

function Status({pattern, favName, onFav = () => {}}) {

	const [overlay, setOverlay] = useState(false);
	const vr = useRef(null);

	let props = {style: {}};
	if (pattern instanceof Sequence) {
		let hexes = pattern.colors.map(c => c.hex());
		props.style.background = `linear-gradient(rgba(0, 0, 0, 0.3)), linear-gradient(75deg, ${hexes})`;
	} else if (pattern instanceof Solid) {
		props.style.background = "linear-gradient(rgba(0, 0, 0, 0.3)), " + pattern.color.hex();
	}

	return <div id="preset-page-status">
		<div id="preset-page-status-indicator" {...props}>
		{ overlay ?
			<>
				<span>Name:</span>
				<input ref={vr} width={10}/>
				<button onClick={() => {
					onFav(vr.current.value, pattern);
					vr.current.value = "";
					setOverlay(false);
				}}>Yes</button>
				<button onClick={() => setOverlay(false)}>No</button>
			</>
			:
			<>
				<h2 style={{display: "inline-block", lineHeight: "70px", margin: "0 10px"}}>Current Pattern</h2>
				{ favName === null ? <button className="fav-indicator" onClick={() => setOverlay(true)}>Add Favorite</button> : <h4 className="fav-indicator">Preset "{favName}"</h4>}
			</>
		}
		</div>
	</div>;
}

export function PresetPage() {
	const [presets, setPresets] = useState([]);
	const [pattern, setPattern] = useState(Solid.fromArr([0, 0, 0]));
	const [deleting, setDeleting] = useState(false);
	function toggleDeleting() {
		setDeleting(~deleting);
	}

	let favName = null;
	if (pattern.fingerprint() === "SOLID|0|0|0") {
		favName = "OFF";
	} else Object.entries(presets).forEach(([k, p]) => {
			if (p.fingerprint() == pattern.fingerprint()) {
				favName = k;
				return;
			}
		});

	async function getFavs() {
		const favs = await fetch("/api/favorites");
		const data = await favs.json()

		const pres = {};
		Object.entries(data).forEach(([name, patternJSON]) => {
			pres[name] = parsePattern(patternJSON);
		});
		setPresets(pres);
	}

	async function getStatus() {
		const stat = await fetch("/api/lights/status");
		const statObj = await stat.json();
		setPattern(parsePattern(statObj));
	}

	useEffect(() => {getFavs()}, []);
	useEffect(() => {getStatus()}, []);

	async function handleSavePreset(name, pattern) {
		const resp = await fetch("/api/favorites", {
			method: "POST",
			body: JSON.stringify({name, pattern: pattern.getPattern()}),
		});
		if (!resp.ok) {
			console.log("an issue.");
			return
		}
		await getFavs();
	}

	return <>
		<Status pattern={pattern} favName={favName} onFav={handleSavePreset}/>

		<h2>Presets</h2>
		<button onClick={toggleDeleting}>{deleting ? "Cancel" : "Edit"}</button>
		<br/>
		<div className="preset-page-content">
			{
				Object.entries(presets).map(([colorName, pattern]) => {
					return <div key={colorName} className="preset">
						{deleting ? <div  className="preset-overlay">
							<button>X</button>
						</div> : ""}
						<PresetButton 
							setPattern={() => {
								setStatus(pattern.getPattern())
									.then(res => res.json())
									.then(res => setPattern(parsePattern(res)));
							}}
							setting={pattern}
							msg={colorName}
							className={"preset-page-button"}
						/>
					</div>;
				}) 
			}
		</div>
	
	</>;
}
