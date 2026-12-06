package gles

const VertexShaderES300 = `#version 300 es
precision highp float;

layout(location = 0) in vec2 aPos;
layout(location = 1) in vec2 aUV;
layout(location = 2) in vec4 aColor;
layout(location = 3) in float aMode;

uniform vec2 uViewport;

out vec2 vUV;
out vec4 vColor;
out float vMode;

void main() {
    vec2 ndc = (aPos / uViewport) * 2.0 - 1.0;
    gl_Position = vec4(ndc.x, -ndc.y, 0.0, 1.0);
    vUV = aUV;
    vColor = aColor;
    vMode = aMode;
}
`

const FragmentShaderES300 = `#version 300 es
precision mediump float;

in vec2 vUV;
in vec4 vColor;
in float vMode;

uniform sampler2D uTexture;

out vec4 fragColor;

void main() {
    if (vMode > 0.5) {
        vec4 texel = texture(uTexture, vUV);
        // Premultiply straight-alpha texel before multiplying by premultiplied vertex tint.
        vec4 pmTex = vec4(texel.rgb * texel.a, texel.a);
        fragColor = pmTex * vColor;
    } else {
        fragColor = vColor;
    }
}
`
