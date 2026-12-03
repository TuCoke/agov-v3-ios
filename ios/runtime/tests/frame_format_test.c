#include "../app/frame_format.h"
#include <assert.h>

int main(void) {
    const uint8_t reference[40] = {
        'A','G','V','F', 0,0,0,1, 0,0,0,7, 0,0,0,2, 0,0,0,1,
        0,0,0,8, 0,0,0,1, 0,0,0,1, 0,0,0,2, 0,0,0,0
    };
    AGFrameFields f;
    uint8_t result[40];
    assert(AGReadHeader(reference,48,&f));
    assert(f.sequence==UINT64_C(0x100000002) && f.display==7 && f.width==2 && f.height==1);
    AGWriteHeader(result,f);
    assert(!memcmp(result,reference,40));
    assert(!AGReadHeader(result,47,&f));
    result[20]=255;
    assert(!AGReadHeader(result,48,&f));
    memcpy(result,reference,40);
    memset(result+12,0,12);
    result[39]=1;
    assert(AGReadHeader(result,40,&f) && f.kind==1);
    result[39]=3;
    assert(!AGReadHeader(result,40,&f));
    result[0]=0;
    assert(!AGReadHeader(result,40,&f));
    return 0;
}
