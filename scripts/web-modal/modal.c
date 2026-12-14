// SIMD for the measured Modal bank. No heap, data segment or stack use.
// All pointers refer to Go-owned arrays in the imported WebAssembly memory.
#include <wasm_simd128.h>

#define load(x) wasm_v128_load(x)
#define store(x,v) wasm_v128_store(x,v)
#define mul wasm_f32x4_mul
#define add wasm_f32x4_add
#define sub wasm_f32x4_sub
#define splat wasm_f32x4_splat

// Match ModalStringGroup.soaBuf and the original scalar operation order.
float advance(float *re, int n, int strings, const float *weights, float *out,
              float cross, float bridge, float drive) {
    float *im = re+n;
    const float *cosine=re+2*n, *sine=re+3*n, *decay=re+4*n, *gain=re+7*n;
    const float *res=re+8*n;
    int width=n/strings;
    float sample=0;
    for(int si=0;si<strings;si++){
        float sum=0;
        v128_t force=splat(drive*weights[si]*.55f);
        for(int i=si*width;i<(si+1)*width;i+=4){
            v128_t r=load(re+i), y=load(im+i);
            v128_t c=load(cosine+i), s=load(sine+i), d=load(decay+i);
            r=add(r,mul(force,load(res+i)));
            v128_t x=mul(d,sub(mul(r,c),mul(y,s)));
            store(re+i,x);
            store(im+i,mul(d,add(mul(r,s),mul(y,c))));
            v128_t z=mul(x,load(gain+i));
            sum+=wasm_f32x4_extract_lane(z,0);
            sum+=wasm_f32x4_extract_lane(z,1);
            sum+=wasm_f32x4_extract_lane(z,2);
            sum+=wasm_f32x4_extract_lane(z,3);
        }
        out[si]=sum;
        sample+=weights[si]*sum;
    }
    for(int si=0;si<strings;si++){
        v128_t force=splat(weights[si]*(cross*(sample-out[si])-bridge*sample));
        for(int i=si*width;i<(si+1)*width;i+=4)
            store(re+i,add(load(re+i),mul(force,load(gain+i))));
    }
    return sample;
}
