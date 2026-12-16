// Stereo post-render room from the original Kawai / Meta listening study.
// Input and output are interleaved stereo float32 at 48 kHz.
#include <math.h>
#include <stdio.h>

static float line[16][4096], damp[16], history[4096];

int main(void) {
    const int delay[] = {911, 1031, 1153, 1249, 1373, 1493, 1583, 1699,
                         1811, 1999, 2131, 2281, 2417, 2591, 2741, 2903};
    const int tap[2][8] = {
        {509, 863, 1081, 1319, 1577, 1729, 2099, 2309},
        {613, 719, 1151, 1277, 1459, 1901, 2003, 2437}
    };
    const float amp[] = {.104, .088, -.078, .067, -.058, .048, .042, -.035};
    float gain[16], low = 0, air = 0, v[16], in[2], out[2];
    for (int i = 0; i < 16; i++)
        gain[i] = pow(.001, delay[i] / (48000. * 1.8));

    for (int n = 0; n < 40 * 48000; n++) {
        if (fread(in, sizeof(float), 2, stdin) != 2) {
            if (ferror(stdin) || n < 39 * 48000) return 1;
            in[0] = in[1] = 0;
        }
        float x = .5f * (in[0] + in[1]);
        low += .015f * (x - low);
        air += .65f * (x - low - air);
        history[n & 4095] = air;

        for (int i = 0; i < 16; i++) {
            float a = line[i][(n - delay[i]) & 4095];
            damp[i] += .665f * (a - damp[i]);
            v[i] = gain[i] * damp[i];
        }
        // Hadamard mixing followed by normalization in the feedback path.
        for (int k = 1; k < 16; k *= 2)
            for (int j = 0; j < 16; j += 2*k)
                for (int i = j; i < j+k; i++) {
                    float a = v[i], b = v[i+k];
                    v[i] = a + b;
                    v[i+k] = a - b;
                }
        for (int c = 0; c < 2; c++) {
            float w = .044f * v[c+3];
            for (int j = 0; j < 8; j++)
                w += amp[j] * history[(n - tap[c][j]) & 4095];
            out[c] = in[c] + 2.238721f * w;
        }
        for (int i = 0; i < 16; i++)
            line[i][n & 4095] = .25f * v[i] + (i % 3 == 0 ? -1 : 1) * history[(n - 654 - i*17) & 4095];
        if (fwrite(out, sizeof(float), 2, stdout) != 2) return 1;
    }
    return fflush(stdout) == EOF;
}
