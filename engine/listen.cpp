// Input: signed little-endian 16 kHz mono PCM via stdin. UTF-8 output.
#include "whisper.h"
#include <algorithm>
#include <cstdio>
#include <cstdlib>
#include <cstdint>
#include <vector>
#ifdef _WIN32
#include <io.h>
#include <fcntl.h>
#endif

int main(int argc, char **argv) {
    if (argc != 4) return 2;
#ifdef _WIN32
    _setmode(_fileno(stdin), _O_BINARY);
    _setmode(_fileno(stdout), _O_BINARY);
#endif
    std::vector<float> audio;
    int16_t block[8192];
    size_t n;
    while ((n=fread(block, sizeof(int16_t), 8192, stdin)) != 0) {
        if (audio.size()+n>16000u*610) return 3;
        for(size_t i=0; i<n; i++) audio.push_back(block[i]/32768.f);
    }
    if (audio.empty()) return 4;
    audio.resize(std::max<size_t>(audio.size(), 17600), 0.f);
    whisper_context_params cp = whisper_context_default_params();
    cp.use_gpu = false;
    auto *ctx = whisper_init_from_file_with_params(argv[1],cp);
    if (!ctx) return 5;
    auto p = whisper_full_default_params(WHISPER_SAMPLING_BEAM_SEARCH);
    p.n_threads = std::clamp(atoi(argv[3]),1,12);
    p.beam_search.beam_size = 3;
    p.language = argv[2];
    p.print_progress = p.print_realtime = p.print_timestamps = p.print_special = false;
    p.suppress_nst = true;
    p.temperature_inc = 0.4f;
    if (whisper_full(ctx,p,audio.data(),(int)audio.size()) != 0) {
        whisper_free(ctx);
        return 6;
    }
    for(int i=0; i<whisper_full_n_segments(ctx); ++i) {
        fputs(whisper_full_get_segment_text(ctx,i),stdout);
        fputc('\n',stdout);
    }
    whisper_free(ctx);
    return 0;
}
