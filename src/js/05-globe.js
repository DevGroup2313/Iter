/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   The globe: raised gold lands on lapis, drawn live, in the same light as the rendered globe (three small balls of that light are
   looked up by the way each point faces). It turns under the hand with weight, comes to a country on a spring, and lights the
   country chosen. */
"use strict";
var Globe = (function () {
  var VS = "#version 300 es\nin vec2 a;void main(){gl_Position=vec4(a,0.,1.);}";
  var FS = [
"#version 300 es",
"precision highp float;precision highp int;precision highp sampler2D;",
"uniform vec2 uRes;uniform float uW;uniform vec2 uC;uniform mat3 uRot;uniform float uNight;uniform float uTime;",
"uniform sampler2D uCoast,uEast,uNorth,uIds,uLut,uBall,uNoise;uniform vec2 uIdSize;uniform float uSel,uHot,uSelK,uHotK,uServed;uniform vec4 uSelAt;",
"uniform sampler2D uLines,uBreak,uAura,uDepth,uFx;uniform float uOpen,uEdge,uLife;uniform vec2 uLean;","out vec4 o;",
"const float D=4.7,F=70./36.,PI=3.14159265;",
/* where a ball shows the point that faces this way */
"vec2 ballAt(vec3 n){float zm=1./D+.012;if(n.z<zm){n=vec3(n.xy*(sqrt(1.-zm*zm)/max(length(n.xy),1e-4)),zm);}return .5+vec2(1.,-1.)*F*n.xy/(D-n.z);}",
"vec3 ball(vec3 n,float k){vec2 p=ballAt(n);return texture(uBall,vec2((clamp(p.x,.002,.998)+k)/3.,p.y)).rgb;}",
"vec4 tri(vec3 q,float s){vec3 w=abs(q);w=w*w*w;w/=w.x+w.y+w.z;return texture(uNoise,q.yz*s)*w.x+texture(uNoise,q.zx*s+.37)*w.y+texture(uNoise,q.xy*s+.71)*w.z;}",
"vec2 lonlat(vec3 q){return vec2(atan(q.y,q.x)/(2.*PI)+.5,.5-asin(clamp(q.z,-1.,1.))/PI);}",
"vec2 pu(vec2 b){return vec2(.5+b.x,.5-b.y);}",
"vec3 li(vec3 c){return pow(max(c,0.),vec3(2.2));}",
/* the hidden world, at this point of the picture: its water running, its windows alive, its far mist drifting */
"vec4 world(vec2 b){vec4 fx=texture(uFx,pu(b));vec4 w=texture(uBreak,pu(b));if(uLife<=0.)return w;",
" if(fx.r>.02){vec2 dir=b.y>-.055?vec2(.03,-1.):normalize(vec2(.62,-.78));float L=.026,a=fract(uTime*.62),c=fract(a+.5);vec2 p1=b-dir*L*a,p2=b-dir*L*c;",
"  vec4 w1=texture(uBreak,pu(p1)),w2=texture(uBreak,pu(p2));float k1=texture(uFx,pu(p1)).r,k2=texture(uFx,pu(p2)).r;w1=mix(w,w1,smoothstep(.2,.7,k1));w2=mix(w,w2,smoothstep(.2,.7,k2));",
"  vec4 m=mix(w1,w2,abs(2.*a-1.));float st=texture(uNoise,vec2(b.x*16.,b.y*3.2+uTime*.55)).b;m.rgb*=.93+.20*st;w=mix(w,m,smoothstep(.05,.45,fx.r)*uLife);}",
" if(fx.g>.05){vec2 j=(texture(uNoise,b*7.+vec2(uTime*.05,uTime*.03)).rg-.5)*.010;w=mix(w,texture(uBreak,pu(b+j)),smoothstep(.1,.6,fx.g)*uLife);w.rgb*=1.+.16*fx.g*uLife*(texture(uNoise,b*13.+vec2(-uTime*.06,uTime*.04)).b-.5);}",
" if(fx.b>.02){float f=texture(uNoise,vec2(floor(b.x*40.)*.137+uTime*.11,floor(b.y*40.)*.211)).b;w.rgb*=1.+fx.b*uLife*(.42*(f-.45));}",
" return w;}",
"void main(){",
" vec2 s=(gl_FragCoord.xy-.5*uRes-uC)/uW;float r=length(s),Rs=F/sqrt(D*D-1.);vec2 sp=s;",
" float al=clamp((Rs-r)*uW+.5,0.,1.);if(al<=0.){o=vec4(0.);return;}",
" if(r>Rs*.9992)s*=Rs*.9992/r;",
" vec3 ray=normalize(vec3(s,-F));float b=-D*ray.z,ds=max(b*b-(D*D-1.),0.);vec3 n0=normalize(ray*(b-sqrt(ds))+vec3(0.,0.,D));",
" vec3 q=normalize(uRot*n0);vec2 uv=lonlat(q);",
" vec2 dx=dFdx(uv),dy=dFdy(uv);dx.x-=floor(dx.x+.5);dy.x-=floor(dy.x+.5);",
" float px=1./(uW*F/(D-1.));px=px*(1.+1.5*pow(1.-n0.z,4.))/max(n0.z,.22);",
" float dist=(textureGrad(uCoast,uv,dx,dy).r-.5)*.040;float land=clamp(dist/px+.5,0.,1.);",
" float cl=max(length(q.xy),1e-3);mat3 T=transpose(uRot);vec3 E=T*vec3(-q.y/cl,q.x/cl,0.);vec3 N=cross(n0,E);",
" vec2 sl=(vec2(textureGrad(uEast,uv,dx,dy).r,textureGrad(uNorth,uv,dx,dy).r)-.5)/.42;",
" vec4 n1=tri(q,1.1),n2=tri(q,5.3),n3=tri(q,17.);",
/* the gold: raised lands, a slow unevenness as beaten metal has, a fine grain */
" vec2 g=sl*1.0+(n1.xy-.5)*.16+(n2.xy-.5)*.10+(n3.xy-.5)*.05;",
" vec3 ng=normalize(n0+g.x*E+g.y*N);",
" vec3 gold=ball(ng,0.)*(.955+.09*n2.z);",
/* the lapis: clouds of lighter blue, a fine polish, sparks of pyrite */
" vec2 h=(n2.xy-.5)*.030+(n3.xy-.5)*.018;vec3 ns=normalize(n0+h.x*E+h.y*N);",
" vec4 n4=tri(q+.35*(n1.xyz-.5),2.3);float lap=smoothstep(.28,.80,.42*n1.w+.33*n4.z+.17*n2.w+.08*n3.z);float wisp=pow(max(0.,1.-abs(2.*n4.w-1.)*1.25),5.)*smoothstep(.35,.75,n1.z);",
" vec3 sea=mix(ball(ns,1.),ball(ns,2.),clamp(lap*.62+.30*wisp,0.,1.));",
" vec3 cq=q*74.;vec3 ci=floor(cq),cf=fract(cq)-.5;float hh=fract(sin(dot(ci,vec3(127.1,311.7,74.7)))*43758.5453);",
" vec3 co=fract(sin(vec3(dot(ci,vec3(269.5,183.3,246.1)),dot(ci,vec3(113.5,271.9,124.6)),dot(ci,vec3(419.2,371.9,68.2))))*43758.5453)-.5;",
" float fl=step(.945,hh)*smoothstep(.17,.06,length(cf-co*.55));vec3 fn=normalize(n0+co*.9);",
" sea=mix(sea,ball(fn,0.)*1.12,fl*smoothstep(.25,.6,n0.z)*.8);",
/* the gold stands above the stone: a soft shade beside every coast, deeper on the side away from the lamp */
" vec3 Lv=normalize(vec3(-.55,.60,.0));vec3 Lw=uRot*(Lv-dot(Lv,n0)*n0);",
" float sh=0.;for(int i=1;i<4;i++){vec3 qs=normalize(q+Lw*.0034*float(i));float ds2=(textureLod(uCoast,lonlat(qs),0.).r-.5)*.04;sh+=clamp(ds2/.0025+.5,0.,1.)*(1.1-.25*float(i));}",
" float ao=exp(-max(-dist,0.)/.0042);sea*=1.-.55*clamp(sh*.5,0.,1.)*(1.-land)-.26*ao;",
" gold*=1.-.22*exp(-max(dist,0.)/.0030);",
/* the countries */
" vec2 t=uv*uIdSize-.5;vec2 ti=floor(t),tf=t-ti;float s0=0.,s1=0.,sv=0.;ivec2 I=ivec2(ti);int iw=int(uIdSize.x),ih=int(uIdSize.y);",
" for(int j=0;j<2;j++)for(int i=0;i<2;i++){float w=(i==0?1.-tf.x:tf.x)*(j==0?1.-tf.y:tf.y);ivec2 c=ivec2((I.x+i+iw)%iw,clamp(I.y+j,0,ih-1));",
"  float id=floor(texelFetch(uIds,c,0).r*255.+.5);s0+=w*(abs(id-uSel)<.5?1.:0.);s1+=w*(abs(id-uHot)<.5?1.:0.);sv+=w*texelFetch(uLut,ivec2(int(id),0),0).r;}",
" float bdist=textureGrad(uLines,uv,dx,dy).r*.0130,lw=max(.0011,px*.75);float inl=smoothstep(.0010,.0030,dist);",
" float line=(1.-smoothstep(lw*.45,lw*1.35,bdist))*inl;",
" gold*=1.-.42*line*smoothstep(.10,.42,n0.z);gold+=vec3(.10,.085,.05)*smoothstep(lw*1.2,lw*2.0,bdist)*(1.-smoothstep(lw*2.0,lw*3.4,bdist))*inl*smoothstep(.10,.42,n0.z);",
/* a country without a server: the same gold, paler, as champagne is to honey */
" float un=(1.-sv)*uServed;float gy=dot(gold,vec3(.3,.59,.11));vec3 pale=mix(vec3(gy)*vec3(1.07,.985,.80),gold,.42);pale=mix(pale,vec3(.98,.92,.77),mix(.26,.16,uNight));gold=mix(gold,pale,un);",
/* the chosen country is lit from within: its gold white hot, a bright rim, and a soft light on what lies round it */
" vec3 lit=mix(vec3(1.,.93,.72),vec3(1.,.87,.60),uNight);float gl=0.;",
" if(uSelK>0.&&uSel>.5){float da=acos(clamp(dot(q,uSelAt.xyz),-1.,1.));if(da<uSelAt.w+.16){vec3 e1=normalize(cross(q,vec3(.31,.72,.62))),e2=cross(q,e1);",
"  for(int i=0;i<18;i++){float an=float(i)*2.39996,rd=.082*sqrt((float(i)+.5)/18.);vec2 lu=lonlat(normalize(q+rd*(cos(an)*e1+sin(an)*e2)));",
"   float id=floor(texelFetch(uIds,ivec2((int(lu.x*uIdSize.x)+iw)%iw,clamp(int(lu.y*uIdSize.y),0,ih-1)),0).r*255.+.5);gl+=(abs(id-uSel)<.5?1.:0.)/18.;}}}",
" float ed=s0*max(1.-smoothstep(lw*.8,lw*2.6,bdist),1.-smoothstep(.0,.0032+px,abs(dist)));",
" gold=1.-(1.-gold)*(1.-lit*(.56*s0*uSelK+.17*s1*uHotK));gold=mix(gold,vec3(1.,.985,.90),.80*ed*uSelK);",
" vec3 c=mix(sea,gold,land);c=1.-(1.-c)*(1.-lit*mix(.46,.62,uNight)*gl*(1.-s0)*uSelK);",
" if(uOpen>0.){",
"  float full=smoothstep(.55,1.,uOpen);vec2 e=uLean*Rs,bs=sp-e*n0.z;vec3 au=texture(uAura,pu(bs)).rgb;",
"  c*=1.-mix(.50,.62,uNight)*au.r*full;vec3 warm=mix(vec3(1.,.86,.60),vec3(1.,.80,.48),uNight);",
"  float ne=pow(au.g,mix(1.5,1.25,uNight))*(1.-.7*au.r)*full;vec3 lc=li(c);lc=lc*(1.+mix(1.7,2.6,uNight)*ne*warm)+warm*mix(.10,.085,uNight)*ne*ne*ne;",
"  lc=mix(lc,.6+.4*(1.-exp(-(lc-.6)/.4)),step(vec3(.6),lc));c=pow(max(lc,0.),vec3(1./2.2));",
"  vec2 b=sp;for(int i=0;i<7;i++)b=sp+e*(texture(uDepth,pu(b)).r*2.-1.);",
"  float tm=texture(uAura,pu(b)).b;float k=uOpen*1.30-tm*1.02;",                                  // how long ago this point opened
"  float on=smoothstep(.0,.035,k);vec4 w=world(b);w.a*=on;w.rgb*=on;",
"  float eg=uEdge*smoothstep(-.13,.0,k)*smoothstep(.10,.0,k),core=uEdge*smoothstep(-.022,-.002,k)*smoothstep(.030,.004,k);",                                    // the golden light at the edge as it opens
"  float slate=uEdge*smoothstep(.0,.02,k)*smoothstep(.12,.03,k);w.rgb=mix(w.rgb,vec3(.07,.075,.09)*w.a,slate*.85);",
"  c=c*(1.-w.a)+w.rgb;float hold=step(tm,.995);c=mix(c,vec3(.96,.70,.30),clamp(eg*eg*.80,0.,1.)*hold);c=mix(c,vec3(1.,.95,.78),clamp(core,0.,1.)*hold);",
" }",
" o=vec4(clamp(c,0.,1.)*al,al);",
"}"].join("\n");

  var MV = "#version 300 es\nprecision highp float;in vec4 m;uniform vec2 uRes,uC;uniform float uW,uTime,uAmt,uNight;out float vA;out float vK;" +
    "void main(){float t=fract(m.w+uTime*(.010+.012*m.z)),k=smoothstep(0.,.18,t)*smoothstep(1.,.70,t);vec2 p=m.xy+vec2(.014*sin(6.283*(m.w*3.+uTime*.05*(1.+m.z)))+.010*sin(6.283*(m.z*5.+uTime*.031)),.085*(t-.35));" +
    "float tw=.72+.28*sin(uTime*(.7+m.z*1.3)+m.w*40.);vA=k*tw*uAmt*(.35+.65*m.z);vK=m.z;gl_Position=vec4((p*uW+uC)/uRes*2.,0.,1.);gl_PointSize=uW*(.012+.026*m.z*m.z);}";
  var MF = "#version 300 es\nprecision highp float;in float vA;in float vK;uniform float uNight;out vec4 o;void main(){vec2 d=gl_PointCoord*2.-1.;float r=length(d);float g=exp(-r*r*4.5)*.40+exp(-r*r*60.)*1.0;g*=smoothstep(1.,.7,r);" +
    "vec3 c=mix(vec3(1.,.86,.52),vec3(1.,.74,.34),uNight)+vec3(.0,.16,.30)*exp(-r*r*110.);o=vec4(c*g*vA,g*vA*.72);}";
  function shader(gl, type, src) {
    var s = gl.createShader(type); gl.shaderSource(s, src); gl.compileShader(s);
    if (!gl.getShaderParameter(s, gl.COMPILE_STATUS)) throw new Error(gl.getShaderInfoLog(s) || "shader");
    return s;
  }
  /* soft noise that joins at its edges, made here: x and y slopes, and two heights */
  function noise(gl) {
    var n = 256, a = new Float32Array(n * n * 2), seed = 7, r = function () { seed = (seed * 16807) % 2147483647; return seed / 2147483647; }, i, j, c, o, out = new Uint8Array(n * n * 4);
    for (c = 0; c < 2; c++) for (o = 0; o < 4; o++) {
      var g = 8 << o, v = new Float32Array(g * g), amp = Math.pow(.56, o);
      for (i = 0; i < g * g; i++) v[i] = r();
      for (j = 0; j < n; j++) for (i = 0; i < n; i++) {
        var x = i / n * g, y = j / n * g, x0 = Math.floor(x), y0 = Math.floor(y), fx = x - x0, fy = y - y0; fx = fx * fx * fx * (fx * (fx * 6 - 15) + 10); fy = fy * fy * fy * (fy * (fy * 6 - 15) + 10);
        var p = v[y0 * g + x0], q = v[y0 * g + (x0 + 1) % g], s = v[((y0 + 1) % g) * g + x0], t = v[((y0 + 1) % g) * g + (x0 + 1) % g];
        a[(j * n + i) * 2 + c] += amp * ((p * (1 - fx) + q * fx) * (1 - fy) + (s * (1 - fx) + t * fx) * fy);
      }
    }
    var lo = [9, 9], hi = [0, 0];
    for (i = 0; i < n * n * 2; i++) { lo[i % 2] = Math.min(lo[i % 2], a[i]); hi[i % 2] = Math.max(hi[i % 2], a[i]); }
    for (i = 0; i < n * n * 2; i++) a[i] = (a[i] - lo[i % 2]) / (hi[i % 2] - lo[i % 2]);
    for (j = 0; j < n; j++) for (i = 0; i < n; i++) {
      var k = j * n + i, gx = a[(j * n + (i + 1) % n) * 2] - a[(j * n + (i + n - 1) % n) * 2], gy = a[(((j + 1) % n) * n + i) * 2] - a[(((j + n - 1) % n) * n + i) * 2];
      out[k * 4] = Math.max(0, Math.min(255, 127.5 + gx * 1100)); out[k * 4 + 1] = Math.max(0, Math.min(255, 127.5 + gy * 1100)); out[k * 4 + 2] = a[k * 2] * 255; out[k * 4 + 3] = a[k * 2 + 1] * 255;
    }
    var tx = gl.createTexture(); gl.bindTexture(gl.TEXTURE_2D, tx);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, n, n, 0, gl.RGBA, gl.UNSIGNED_BYTE, out); gl.generateMipmap(gl.TEXTURE_2D);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR); return tx;
  }
  function make(canvas, opt) {
    var gl = canvas.getContext("webgl2", { alpha: true, premultipliedAlpha: true, antialias: false, preserveDrawingBuffer: !!opt.keep }); if (!gl) return null;
    var pr = gl.createProgram(); gl.attachShader(pr, shader(gl, gl.VERTEX_SHADER, VS)); gl.attachShader(pr, shader(gl, gl.FRAGMENT_SHADER, FS));
    gl.bindAttribLocation(pr, 0, "a"); gl.linkProgram(pr); if (!gl.getProgramParameter(pr, gl.LINK_STATUS)) throw new Error(gl.getProgramInfoLog(pr) || "link");
    gl.useProgram(pr); gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer()); gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW); gl.enableVertexAttribArray(0); gl.vertexAttribPointer(0, 2, gl.FLOAT, false, 0, 0);
    var U = {}; ["uRes", "uW", "uC", "uRot", "uNight", "uTime", "uCoast", "uEast", "uNorth", "uIds", "uLut", "uBall", "uNoise", "uIdSize", "uSel", "uHot", "uSelK", "uHotK", "uServed", "uSelAt", "uLines", "uBreak", "uAura", "uDepth", "uFx", "uOpen", "uEdge", "uLife", "uLean"].forEach(function (k) { U[k] = gl.getUniformLocation(pr, k); });
    var an = gl.getExtension("EXT_texture_filter_anisotropic");
    function image(im, mip, one, pre) {
      var t = gl.createTexture(); gl.bindTexture(gl.TEXTURE_2D, t); gl.pixelStorei(gl.UNPACK_COLORSPACE_CONVERSION_WEBGL, gl.NONE); gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, !!pre);
      gl.texImage2D(gl.TEXTURE_2D, 0, one ? gl.R8 : gl.RGBA, one ? gl.RED : gl.RGBA, gl.UNSIGNED_BYTE, im);
      if (mip) { gl.generateMipmap(gl.TEXTURE_2D); gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR); if (an) gl.texParameterf(gl.TEXTURE_2D, an.TEXTURE_MAX_ANISOTROPY_EXT, 8); }
      else { gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR); gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE); gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE); }
      return t;
    }
    var T = { coast: image(opt.coast, true, true), east: image(opt.east, true, true), north: image(opt.north, true, true), lines: image(opt.lines, true, true), noise: noise(gl), balls: { day: image(opt.balls.day, false), night: image(opt.balls.night, false) } };
    gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, false); T.ids = gl.createTexture(); gl.bindTexture(gl.TEXTURE_2D, T.ids); gl.pixelStorei(gl.UNPACK_ALIGNMENT, 1);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.R8, opt.idw, opt.idh, 0, gl.RED, gl.UNSIGNED_BYTE, opt.ids); gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST); gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
    T.lut = gl.createTexture(); gl.bindTexture(gl.TEXTURE_2D, T.lut); gl.texImage2D(gl.TEXTURE_2D, 0, gl.R8, 256, 1, 0, gl.RED, gl.UNSIGNED_BYTE, opt.served); gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST); gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
    var W = opt.world ? { day: image(opt.world.day, true, false, true), night: image(opt.world.night, true, false, true), aura: image(opt.world.aura, false), depth: image(opt.world.depth, false, true), fx: image(opt.world.fx, false) } : null;
    ["uCoast", "uEast", "uNorth", "uIds", "uLut", "uBall", "uNoise", "uLines", "uBreak", "uAura", "uDepth", "uFx"].forEach(function (k, i) { gl.uniform1i(U[k], i); });
    var mp = null, MU = {}, mb, vb = gl.createBuffer(), NM = 52;
    if (W) {
      mp = gl.createProgram(); gl.attachShader(mp, shader(gl, gl.VERTEX_SHADER, MV)); gl.attachShader(mp, shader(gl, gl.FRAGMENT_SHADER, MF)); gl.bindAttribLocation(mp, 1, "m"); gl.linkProgram(mp);
      if (!gl.getProgramParameter(mp, gl.LINK_STATUS)) throw new Error(gl.getProgramInfoLog(mp) || "motes");
      ["uRes", "uC", "uW", "uTime", "uAmt", "uNight"].forEach(function (k) { MU[k] = gl.getUniformLocation(mp, k); });
      var a = [], sd = 11, r = function () { sd = (sd * 48271) % 2147483647; return sd / 2147483647; };
      for (var i = 0; i < NM; i++) {                                             /* most over the low lip, some in the valley's air */
        var low = i < NM * .62, an = low ? -Math.PI * (.12 + .76 * r()) : 2 * Math.PI * r(), rr = low ? .250 + .125 * r() : .17 * Math.sqrt(r());
        a.push(.005 + Math.cos(an) * rr * 1.05, (low ? .0 : .03) + Math.sin(an) * rr, r(), r());
      }
      gl.bindBuffer(gl.ARRAY_BUFFER, vb); gl.bufferData(gl.ARRAY_BUFFER, new Float32Array(a), gl.STATIC_DRAW); gl.enableVertexAttribArray(1); gl.vertexAttribPointer(1, 4, gl.FLOAT, false, 0, 0);
      gl.useProgram(pr);
    }
    gl.uniform2f(U.uIdSize, opt.idw, opt.idh);
    return {
      gl: gl,
      /* whether anything stands in the middle, asked in the same moment as it was drawn */
      there: function () { var a = new Uint8Array(4); gl.readPixels(canvas.width >> 1, canvas.height >> 1, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, a); return a[3] > 250; },
      /* which countries have a server: one byte for each number */
      serve: function (a) { gl.activeTexture(gl.TEXTURE0); gl.bindTexture(gl.TEXTURE_2D, T.lut); gl.pixelStorei(gl.UNPACK_ALIGNMENT, 1); gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, false); gl.texImage2D(gl.TEXTURE_2D, 0, gl.R8, 256, 1, 0, gl.RED, gl.UNSIGNED_BYTE, a); },
      draw: function (st) {
        gl.viewport(0, 0, canvas.width, canvas.height); gl.useProgram(pr); gl.disable(gl.BLEND);
        [T.coast, T.east, T.north, T.ids, T.lut, st.night ? T.balls.night : T.balls.day, T.noise, T.lines].concat(W ? [st.night ? W.night : W.day, W.aura, W.depth, W.fx] : []).forEach(function (t, i) { gl.activeTexture(gl.TEXTURE0 + i); gl.bindTexture(gl.TEXTURE_2D, t); });
        gl.uniform2f(U.uRes, canvas.width, canvas.height); gl.uniform1f(U.uW, st.w); gl.uniform2f(U.uC, st.cx || 0, st.cy || 0); gl.uniformMatrix3fv(U.uRot, false, st.rot);
        gl.uniform1f(U.uNight, st.night ? 1 : 0); gl.uniform1f(U.uTime, st.time || 0); gl.uniform1f(U.uSel, st.sel || -1); gl.uniform1f(U.uHot, st.hot || -1); gl.uniform1f(U.uSelK, st.selK || 0); gl.uniform1f(U.uHotK, st.hotK || 0); gl.uniform1f(U.uServed, st.served === undefined ? 1 : st.served); gl.uniform4fv(U.uSelAt, st.selAt || [0, 0, 1, 4]);
        gl.uniform1f(U.uOpen, W ? st.open || 0 : 0); gl.uniform1f(U.uEdge, st.edge || 0); gl.uniform1f(U.uLife, st.life || 0); gl.uniform2f(U.uLean, st.leanX || 0, st.leanY || 0);
        gl.drawArrays(gl.TRIANGLES, 0, 3);
        if (mp && st.motes > 0) {
          gl.useProgram(mp); gl.enable(gl.BLEND); gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
          gl.uniform2f(MU.uRes, canvas.width, canvas.height); gl.uniform2f(MU.uC, st.cx || 0, st.cy || 0); gl.uniform1f(MU.uW, st.w); gl.uniform1f(MU.uTime, st.time || 0); gl.uniform1f(MU.uAmt, st.motes); gl.uniform1f(MU.uNight, st.night ? 1 : 0);
          gl.drawArrays(gl.POINTS, 0, NM);
        }
      }
    };
  }
  /* the turn that brings a place (degrees) to the middle: column major, from the eye's axes to the earth's */
  function look(lon, lat) {
    var o = lon * Math.PI / 180, a = lat * Math.PI / 180, so = Math.sin(o), c = Math.cos(o), sa = Math.sin(a), ca = Math.cos(a);
    return [-so, c, 0, -sa * c, -sa * so, ca, ca * c, ca * so, sa];
  }
  return { make: make, look: look };
})();
