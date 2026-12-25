package app

// 隐现 (latent) is a scene of the living backdrop: a slow mesh of the
// cover's colors under a band of light printed in two colors by a Bayer
// ordered dither, as if on a printed page. Ported in spirit from the scene
// of the same name in upstream Cloudy 1.5.5.
const latentSource = sceneHead + sceneNoise + `


func latentMesh(p vec2, size vec2) vec3 {
	q := (p - 0.5*size) / 1.025;
	uv := vec2(q.x, -q.y) / min(size.x, size.y) + 0.5;
	t := 0.5 * (Time * 0.55 + 3.0);
	rad := smoothstep(0.0, 1.0, length(uv - 0.5));
	ce := 1.0 - rad;
	for i := 1; i <= 2; i++ {
		fi := float(i);
		uv.x += 0.8 * ce / fi * sin(t + fi * 0.4 * smoothstep(0.0, 1.0, uv.y)) * cos(0.2 * t + fi * 2.4 * smoothstep(0.0, 1.0, uv.y));
		uv.y += 0.8 * ce / fi * cos(t + fi * 2.0 * smoothstep(0.0, 1.0, uv.x));
	}
	a := -0.3 * (0.1 + 0.35 * Bass) * rad;
	d := uv - 0.5;
	ur := vec2(cos(a) * d.x - sin(a) * d.y, sin(a) * d.x + cos(a) * d.y) + 0.5;
	col := A.rgb * 0.0;
	tw := 0.0;
	for i := 0; i < 6; i++ {
		fi := float(i);
		pa := fi * 0.37;
		pb := 0.6 + fract(fi / 3.0) * 0.9;
		pc := 0.8 + fract((fi + 1.0) / 4.0);
		at := 0.5 + 0.5 * vec2(sin(t * pb + pa), cos(t * pc + pa * 1.5));
		w := 1.0 / (pow(length(ur - at), 3.5) + 0.001);
		c := A.rgb;
		if i == 1 { c = B.rgb }
		if i == 2 { c = C.rgb }
		if i == 3 { c = mix(A.rgb, C.rgb, 0.5) }
		if i == 4 { c = mix(B.rgb, Deep.rgb, 0.45) }
		if i == 5 { c = mix(C.rgb, vec3(1.0), 0.35) }
		col += c * w;
		tw += w;
	}
	col /= tw;
	l := dot(col, vec3(0.2126, 0.7152, 0.0722));
	col = clamp(mix(vec3(l), col, 1.25), 0.0, 1.0);
	return col * (0.92 + 0.16 * (0.35 + 0.65 * Bass));
}

func latentWarp(cell vec2) float {
	su := (cell / (2.5 + 0.9 * Bass) / 0.6 + 0.5) * 0.003;
	t := 0.5 * Time * 0.6 + 1.7;
	for i := 1; i < 6; i++ {
		fi := float(i);
		su.x += 0.6 / fi * cos(fi * 2.5 * su.y + t);
		su.y += 0.6 / fi * cos(fi * 1.5 * su.x + t);
	}
	sh := 0.15 / max(0.001, abs(sin(t - su.y - su.x)));
	return smoothstep(0.02, 1.0, sh);
}

func latentBayer2(x float, y float) float {
	return mod(2.0 * x + 3.0 * y, 4.0);
}

func latentBayer4(c vec2) float {
	q := mod(c, 4.0);
	lo := mod(q, 2.0);
	hi := floor(q / 2.0);
	return (4.0 * latentBayer2(lo.x, lo.y) + latentBayer2(hi.x, hi.y)) / 16.0;
}

func latentSoft(b vec3, s vec3) vec3 {
	d := mix(((16.0 * b - 12.0) * b + 4.0) * b, sqrt(b), step(0.25, b));
	return mix(b - (1.0 - 2.0 * s) * b * (1.0 - b), b + (2.0 * s - 1.0) * (d - b), step(0.5, s));
}

func Fragment(dst vec4, pos vec2) vec4 {
	size := rectSize();
	col := latentMesh(pos, size);
	px := max(1.5, size.y / 360.0 * 2.5);
	g := (pos - 0.5 * size) / px;
	cell := (floor(g) + 0.5) * px;
	res := step(0.5, latentWarp(vec2(cell.x, -cell.y)) + latentBayer4(floor(g)) - 0.5);
	band := mix(Deep.rgb * 1.25, C.rgb * 0.95, res);
	col = latentSoft(col, band);
	col = mix(col, Deep.rgb * 0.35, 0.32 + 0.05 * Bass);
	return vec4(col, 1.0);
}
`
