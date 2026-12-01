// The radix 2, 3, 4 and 5 arithmetic in match_butterflies.h is adapted to standalone C from modules/core/src/dxt.cpp (OpenCV 4.10.0). No OpenCV headers, object files or libraries are used.
// https://github.com/opencv/opencv/blob/4.10.0/modules/core/src/dxt.cpp
/*M///////////////////////////////////////////////////////////////////////////////////////
//
//  IMPORTANT: READ BEFORE DOWNLOADING, COPYING, INSTALLING OR USING.
//
//  By downloading, copying, installing or using the software you agree to this license.
//  If you do not agree to this license, do not download, install,
//  copy or use the software.
//
//
//                        Intel License Agreement
//                For Open Source Computer Vision Library
//
// Copyright (C) 2000, Intel Corporation, all rights reserved.
// Third party copyrights are property of their respective owners.
//
// Redistribution and use in source and binary forms, with or without modification,
// are permitted provided that the following conditions are met:
//
//   * Redistribution's of source code must retain the above copyright notice,
//     this list of conditions and the following disclaimer.
//
//   * Redistribution's in binary form must reproduce the above copyright notice,
//     this list of conditions and the following disclaimer in the documentation
//     and/or other materials provided with the distribution.
//
//   * The name of Intel Corporation may not be used to endorse or promote products
//     derived from this software without specific prior written permission.
//
// This software is provided by the copyright holders and contributors "as is" and
// any express or implied warranties, including, but not limited to, the implied
// warranties of merchantability and fitness for a particular purpose are disclaimed.
// In no event shall the Intel Corporation or contributors be liable for any direct,
// indirect, incidental, special, exemplary, or consequential damages
// (including, but not limited to, procurement of substitute goods or services;
// loss of use, data, or profits; or business interruption) however caused
// and on any theory of liability, whether in contract, strict liability,
// or tort (including negligence or otherwise) arising in any way out of
// the use of this software, even if advised of the possibility of such damage.
//
//M*/

/*
                                 Apache License
                           Version 2.0, January 2004
                        http://www.apache.org/licenses/

   TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION

   1. Definitions.

      "License" shall mean the terms and conditions for use, reproduction,
      and distribution as defined by Sections 1 through 9 of this document.

      "Licensor" shall mean the copyright owner or entity authorized by
      the copyright owner that is granting the License.

      "Legal Entity" shall mean the union of the acting entity and all
      other entities that control, are controlled by, or are under common
      control with that entity. For the purposes of this definition,
      "control" means (i) the power, direct or indirect, to cause the
      direction or management of such entity, whether by contract or
      otherwise, or (ii) ownership of fifty percent (50%) or more of the
      outstanding shares, or (iii) beneficial ownership of such entity.

      "You" (or "Your") shall mean an individual or Legal Entity
      exercising permissions granted by this License.

      "Source" form shall mean the preferred form for making modifications,
      including but not limited to software source code, documentation
      source, and configuration files.

      "Object" form shall mean any form resulting from mechanical
      transformation or translation of a Source form, including but
      not limited to compiled object code, generated documentation,
      and conversions to other media types.

      "Work" shall mean the work of authorship, whether in Source or
      Object form, made available under the License, as indicated by a
      copyright notice that is included in or attached to the work
      (an example is provided in the Appendix below).

      "Derivative Works" shall mean any work, whether in Source or Object
      form, that is based on (or derived from) the Work and for which the
      editorial revisions, annotations, elaborations, or other modifications
      represent, as a whole, an original work of authorship. For the purposes
      of this License, Derivative Works shall not include works that remain
      separable from, or merely link (or bind by name) to the interfaces of,
      the Work and Derivative Works thereof.

      "Contribution" shall mean any work of authorship, including
      the original version of the Work and any modifications or additions
      to that Work or Derivative Works thereof, that is intentionally
      submitted to Licensor for inclusion in the Work by the copyright owner
      or by an individual or Legal Entity authorized to submit on behalf of
      the copyright owner. For the purposes of this definition, "submitted"
      means any form of electronic, verbal, or written communication sent
      to the Licensor or its representatives, including but not limited to
      communication on electronic mailing lists, source code control systems,
      and issue tracking systems that are managed by, or on behalf of, the
      Licensor for the purpose of discussing and improving the Work, but
      excluding communication that is conspicuously marked or otherwise
      designated in writing by the copyright owner as "Not a Contribution."

      "Contributor" shall mean Licensor and any individual or Legal Entity
      on behalf of whom a Contribution has been received by Licensor and
      subsequently incorporated within the Work.

   2. Grant of Copyright License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      copyright license to reproduce, prepare Derivative Works of,
      publicly display, publicly perform, sublicense, and distribute the
      Work and such Derivative Works in Source or Object form.

   3. Grant of Patent License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      (except as stated in this section) patent license to make, have made,
      use, offer to sell, sell, import, and otherwise transfer the Work,
      where such license applies only to those patent claims licensable
      by such Contributor that are necessarily infringed by their
      Contribution(s) alone or by combination of their Contribution(s)
      with the Work to which such Contribution(s) was submitted. If You
      institute patent litigation against any entity (including a
      cross-claim or counterclaim in a lawsuit) alleging that the Work
      or a Contribution incorporated within the Work constitutes direct
      or contributory patent infringement, then any patent licenses
      granted to You under this License for that Work shall terminate
      as of the date such litigation is filed.

   4. Redistribution. You may reproduce and distribute copies of the
      Work or Derivative Works thereof in any medium, with or without
      modifications, and in Source or Object form, provided that You
      meet the following conditions:

      (a) You must give any other recipients of the Work or
          Derivative Works a copy of this License; and

      (b) You must cause any modified files to carry prominent notices
          stating that You changed the files; and

      (c) You must retain, in the Source form of any Derivative Works
          that You distribute, all copyright, patent, trademark, and
          attribution notices from the Source form of the Work,
          excluding those notices that do not pertain to any part of
          the Derivative Works; and

      (d) If the Work includes a "NOTICE" text file as part of its
          distribution, then any Derivative Works that You distribute must
          include a readable copy of the attribution notices contained
          within such NOTICE file, excluding those notices that do not
          pertain to any part of the Derivative Works, in at least one
          of the following places: within a NOTICE text file distributed
          as part of the Derivative Works; within the Source form or
          documentation, if provided along with the Derivative Works; or,
          within a display generated by the Derivative Works, if and
          wherever such third-party notices normally appear. The contents
          of the NOTICE file are for informational purposes only and
          do not modify the License. You may add Your own attribution
          notices within Derivative Works that You distribute, alongside
          or as an addendum to the NOTICE text from the Work, provided
          that such additional attribution notices cannot be construed
          as modifying the License.

      You may add Your own copyright statement to Your modifications and
      may provide additional or different license terms and conditions
      for use, reproduction, or distribution of Your modifications, or
      for any such Derivative Works as a whole, provided Your use,
      reproduction, and distribution of the Work otherwise complies with
      the conditions stated in this License.

   5. Submission of Contributions. Unless You explicitly state otherwise,
      any Contribution intentionally submitted for inclusion in the Work
      by You to the Licensor shall be under the terms and conditions of
      this License, without any additional terms or conditions.
      Notwithstanding the above, nothing herein shall supersede or modify
      the terms of any separate license agreement you may have executed
      with Licensor regarding such Contributions.

   6. Trademarks. This License does not grant permission to use the trade
      names, trademarks, service marks, or product names of the Licensor,
      except as required for reasonable and customary use in describing the
      origin of the Work and reproducing the content of the NOTICE file.

   7. Disclaimer of Warranty. Unless required by applicable law or
      agreed to in writing, Licensor provides the Work (and each
      Contributor provides its Contributions) on an "AS IS" BASIS,
      WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or
      implied, including, without limitation, any warranties or conditions
      of TITLE, NON-INFRINGEMENT, MERCHANTABILITY, or FITNESS FOR A
      PARTICULAR PURPOSE. You are solely responsible for determining the
      appropriateness of using or redistributing the Work and assume any
      risks associated with Your exercise of permissions under this License.

   8. Limitation of Liability. In no event and under no legal theory,
      whether in tort (including negligence), contract, or otherwise,
      unless required by applicable law (such as deliberate and grossly
      negligent acts) or agreed to in writing, shall any Contributor be
      liable to You for damages, including any direct, indirect, special,
      incidental, or consequential damages of any character arising as a
      result of this License or out of the use or inability to use the
      Work (including but not limited to damages for loss of goodwill,
      work stoppage, computer failure or malfunction, or any and all
      other commercial damages or losses), even if such Contributor
      has been advised of the possibility of such damages.

   9. Accepting Warranty or Additional Liability. While redistributing
      the Work or Derivative Works thereof, You may choose to offer,
      and charge a fee for, acceptance of support, warranty, indemnity,
      or other liability obligations and/or rights consistent with this
      License. However, in accepting such obligations, You may act only
      on Your own behalf and on Your sole responsibility, not on behalf
      of any other Contributor, and only if You agree to indemnify,
      defend, and hold each Contributor harmless for any liability
      incurred by, or claims asserted against, such Contributor by reason
      of your accepting any such warranty or additional liability.

   END OF TERMS AND CONDITIONS

   APPENDIX: How to apply the Apache License to your work.

      To apply the Apache License to your work, attach the following
      boilerplate notice, with the fields enclosed by brackets "[]"
      replaced with your own identifying information. (Don't include
      the brackets!)  The text should be enclosed in the appropriate
      comment syntax for the file format. We also recommend that a
      file or class name and description of purpose be included on the
      same "printed page" as the copyright notice for easier
      identification within third-party archives.

   Copyright [yyyy] [name of copyright owner]

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
*/
// Standalone C specializations of the fixed-radix numerical butterflies.
static void F(rad2)(Z *dst, int c_n, int n, int dw0, const Z *wave) {
    const int nx = n / 2;
    for (int i = 0; i < c_n; i += n) {
        Z *v = dst + i;
        T r0 = v[0].re + v[nx].re;
        T i0 = v[0].im + v[nx].im;
        T r1 = v[0].re - v[nx].re;
        T i1 = v[0].im - v[nx].im;
        v[0].re = r0;
        v[0].im = i0;
        v[nx].re = r1;
        v[nx].im = i1;

        for (int j = 1, dw = dw0; j < nx; j++, dw += dw0) {
            v = dst + i + j;
            r1 = v[nx].re * wave[dw].re - v[nx].im * wave[dw].im;
            i1 = v[nx].im * wave[dw].re + v[nx].re * wave[dw].im;
            r0 = v[0].re;
            i0 = v[0].im;

            v[0].re = r0 + r1;
            v[0].im = i0 + i1;
            v[nx].re = r0 - r1;
            v[nx].im = i0 - i1;
        }
    }
}
static void F(rad3)(Z *dst, int c_n, int n, int dw0, const Z *wave) {
    const int nx = n / 3;
    for (int i = 0; i < c_n; i += n) {
        {
            Z *v = dst + i;
            T r1 = v[nx].re + v[nx * 2].re;
            T i1 = v[nx].im + v[nx * 2].im;
            T r0 = v[0].re;
            T i0 = v[0].im;
            T r2 = ((T).86602540378443864676) * (v[nx].im - v[nx * 2].im);
            T i2 = ((T).86602540378443864676) * (v[nx * 2].re - v[nx].re);
            v[0].re = r0 + r1;
            v[0].im = i0 + i1;
            r0 -= (T)0.5 * r1;
            i0 -= (T)0.5 * i1;
            v[nx].re = r0 + r2;
            v[nx].im = i0 + i2;
            v[nx * 2].re = r0 - r2;
            v[nx * 2].im = i0 - i2;
        }

        for (int j = 1, dw = dw0; j < nx; j++, dw += dw0) {
            Z *v = dst + i + j;
            T r0 = v[nx].re * wave[dw].re - v[nx].im * wave[dw].im;
            T i0 = v[nx].re * wave[dw].im + v[nx].im * wave[dw].re;
            T i2 = v[nx * 2].re * wave[dw * 2].re - v[nx * 2].im * wave[dw * 2].im;
            T r2 = v[nx * 2].re * wave[dw * 2].im + v[nx * 2].im * wave[dw * 2].re;
            T r1 = r0 + i2;
            T i1 = i0 + r2;

            r2 = ((T).86602540378443864676) * (i0 - r2);
            i2 = ((T).86602540378443864676) * (i2 - r0);
            r0 = v[0].re;
            i0 = v[0].im;
            v[0].re = r0 + r1;
            v[0].im = i0 + i1;
            r0 -= (T)0.5 * r1;
            i0 -= (T)0.5 * i1;
            v[nx].re = r0 + r2;
            v[nx].im = i0 + i2;
            v[nx * 2].re = r0 - r2;
            v[nx * 2].im = i0 - i2;
        }
    }
}
static void F(rad5)(Z *dst, int c_n, int n, int dw0, const Z *wave) {
    const int nx = n / 5;
    for (int i = 0; i < c_n; i += n) {
        for (int j = 0, dw = 0; j < nx; j++, dw += dw0) {
            Z *v0 = dst + i + j;
            Z *v1 = v0 + nx * 2;
            Z *v2 = v1 + nx * 2;

            T r0, i0, r1, i1, r2, i2, r3, i3, r4, i4, r5, i5;

            r3 = v0[nx].re * wave[dw].re - v0[nx].im * wave[dw].im;
            i3 = v0[nx].re * wave[dw].im + v0[nx].im * wave[dw].re;
            r2 = v2[0].re * wave[dw * 4].re - v2[0].im * wave[dw * 4].im;
            i2 = v2[0].re * wave[dw * 4].im + v2[0].im * wave[dw * 4].re;

            r1 = r3 + r2;
            i1 = i3 + i2;
            r3 -= r2;
            i3 -= i2;

            r4 = v1[nx].re * wave[dw * 3].re - v1[nx].im * wave[dw * 3].im;
            i4 = v1[nx].re * wave[dw * 3].im + v1[nx].im * wave[dw * 3].re;
            r0 = v1[0].re * wave[dw * 2].re - v1[0].im * wave[dw * 2].im;
            i0 = v1[0].re * wave[dw * 2].im + v1[0].im * wave[dw * 2].re;

            r2 = r4 + r0;
            i2 = i4 + i0;
            r4 -= r0;
            i4 -= i0;

            r0 = v0[0].re;
            i0 = v0[0].im;
            r5 = r1 + r2;
            i5 = i1 + i2;

            v0[0].re = r0 + r5;
            v0[0].im = i0 + i5;

            r0 -= (T)0.25 * r5;
            i0 -= (T)0.25 * i5;
            r1 = ((T).55901699437494742410) * (r1 - r2);
            i1 = ((T).55901699437494742410) * (i1 - i2);
            r2 = -((T)-.95105651629515357212) * (i3 + i4);
            i2 = ((T)-.95105651629515357212) * (r3 + r4);

            i3 *= -((T).36327126400268044295);
            r3 *= ((T).36327126400268044295);
            i4 *= -((T)-1.53884176858762670128);
            r4 *= ((T)-1.53884176858762670128);

            r5 = r2 + i3;
            i5 = i2 + r3;
            r2 -= i4;
            i2 -= r4;

            r3 = r0 + r1;
            i3 = i0 + i1;
            r0 -= r1;
            i0 -= i1;

            v0[nx].re = r3 + r2;
            v0[nx].im = i3 + i2;
            v2[0].re = r3 - r2;
            v2[0].im = i3 - i2;

            v1[0].re = r0 + r5;
            v1[0].im = i0 + i5;
            v1[nx].re = r0 - r5;
            v1[nx].im = i0 - i5;
        }
    }
}
static void F(rad4)(Z *dst, int c_n, int n, int dw0, const Z *wave) {
    int i, j, dw, nx = n / 4;
    for (i = 0; i < c_n; i += n) {
        Z *v0, *v1;
        T r0, i0, r1, i1, r2, i2, r3, i3, r4, i4;

        v0 = dst + i;
        v1 = v0 + nx * 2;

        r0 = v1[0].re;
        i0 = v1[0].im;
        r4 = v1[nx].re;
        i4 = v1[nx].im;

        r1 = r0 + r4;
        i1 = i0 + i4;
        r3 = i0 - i4;
        i3 = r4 - r0;

        r2 = v0[0].re;
        i2 = v0[0].im;
        r4 = v0[nx].re;
        i4 = v0[nx].im;

        r0 = r2 + r4;
        i0 = i2 + i4;
        r2 -= r4;
        i2 -= i4;

        v0[0].re = r0 + r1;
        v0[0].im = i0 + i1;
        v1[0].re = r0 - r1;
        v1[0].im = i0 - i1;
        v0[nx].re = r2 + r3;
        v0[nx].im = i2 + i3;
        v1[nx].re = r2 - r3;
        v1[nx].im = i2 - i3;

        for (j = 1, dw = dw0; j < nx; j++, dw += dw0) {
            v0 = dst + i + j;
            v1 = v0 + nx * 2;

            r2 = v0[nx].re * wave[dw * 2].re - v0[nx].im * wave[dw * 2].im;
            i2 = v0[nx].re * wave[dw * 2].im + v0[nx].im * wave[dw * 2].re;
            r0 = v1[0].re * wave[dw].im + v1[0].im * wave[dw].re;
            i0 = v1[0].re * wave[dw].re - v1[0].im * wave[dw].im;
            r3 = v1[nx].re * wave[dw * 3].im + v1[nx].im * wave[dw * 3].re;
            i3 = v1[nx].re * wave[dw * 3].re - v1[nx].im * wave[dw * 3].im;

            r1 = i0 + i3;
            i1 = r0 + r3;
            r3 = r0 - r3;
            i3 = i3 - i0;
            r4 = v0[0].re;
            i4 = v0[0].im;

            r0 = r4 + r2;
            i0 = i4 + i2;
            r2 = r4 - r2;
            i2 = i4 - i2;

            v0[0].re = r0 + r1;
            v0[0].im = i0 + i1;
            v1[0].re = r0 - r1;
            v1[0].im = i0 - i1;
            v0[nx].re = r2 + r3;
            v0[nx].im = i2 + i3;
            v1[nx].re = r2 - r3;
            v1[nx].im = i2 - i3;
        }
    }
}
