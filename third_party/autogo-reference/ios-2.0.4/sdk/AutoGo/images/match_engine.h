typedef struct {
    Matcher *m;
    F(Plan) x, y;
    Z *kernel[5];
    int pitch;
    size_t nf;
} F(Engine);
typedef struct {
    F(Engine) * p;
    int id, step, ok;
} F(Job);
typedef struct {
    float dot;
#if MASKED
    float adjust, s2, sub;
#else
    double win2, raw2, dc;
#endif
} F(Moment);
static void *F(worker)(void *vjob) {
    F(Job) *job = vjob;
    F(Engine) *p = job->p;
    Matcher *m = p->m;
    int w = p->x.n, h = p->y.n, extent = w > h ? w : h;
    size_t spec = p->nf, count = (size_t)m->bw * m->bh;
    T *real = malloc((size_t)w * h * sizeof(T));
    Z *arena = malloc((2 * spec + 2 * extent) * sizeof(Z));
    F(Moment) *r = malloc(count * sizeof(*r));
    float *plane = malloc(count * sizeof(float));
    double *col = malloc(2 * (size_t)w * sizeof(double));
    job->ok = real && arena && r && plane && col;
    if (!job->ok)
        goto done;
    Z *freq = arena, *dst = freq + spec, *a = dst + spec, *b = a + extent;
    for (int tile = job->id; tile < m->tiles; tile += job->step) {
        int x = (tile % m->cols) * m->bw, y = (tile / m->cols) * m->bh, u = imin(m->bw, m->nx - x),
            v = imin(m->bh, m->ny - y), sw = u + m->tw - 1, sh = v + m->th - 1;
        memset(r, 0, (size_t)u * v * sizeof(*r));
        for (int c = 0; c < m->cn; c++) {
            const uint8_t *s = m->src[c] + (size_t)y * m->w + x;
            for (int j = 0; j < sh; j++) {
                T *q = real + (size_t)j * w;
                const uint8_t *q0 = s + (size_t)j * m->w;
                for (int i = 0; i < sw; i++)
                    q[i] = q0[i];
                memset(q + sw, 0, (w - sw) * sizeof(T));
            }
            F(fft2)(&p->x, &p->y, real, freq, a, b, 0, sh);
            if (p->kernel[c]) {
                F(product)(dst, freq, p->kernel[c], spec);
                F(fft2)(&p->x, &p->y, real, dst, a, b, 1, v);
                for (int j = 0; j < v; j++)
                    for (int k = 0; k < u; k++)
                        r[j * u + k].dot += (float)real[(size_t)j * w + k];
            }
#if MASKED
            F(product)(dst, freq, p->kernel[m->cn], spec);
            F(fft2)(&p->x, &p->y, real, dst, a, b, 1, v);
            for (int j = 0; j < v; j++)
                for (int k = 0; k < u; k++)
                    plane[j * u + k] = (float)real[(size_t)j * w + k];
            for (int j = 0; j < sh; j++) {
                T *q = real + (size_t)j * w;
                const uint8_t *q0 = s + (size_t)j * m->w;
                for (int i = 0; i < sw; i++) {
                    int z = q0[i];
                    q[i] = z * z;
                }
                memset(q + sw, 0, (w - sw) * sizeof(T));
            }
            F(fft2)(&p->x, &p->y, real, freq, a, b, 0, sh);
            F(product)(dst, freq, p->kernel[m->cn], spec);
            F(fft2)(&p->x, &p->y, real, dst, a, b, 1, v);
            for (int j = 0; j < v; j++)
                for (int k = 0; k < u; k++) {
                    int i = j * u + k;
                    float s0 = plane[i];
                    float adjust = (float)(s0 * (m->centered_sum[c] / m->n));
                    float minus = ((float)(s0 * m->inv)) * (-s0);
                    r[i].adjust += adjust;
                    r[i].sub += minus;
                    r[i].s2 += (float)real[(size_t)j * w + k];
                }
#else
            double *s0 = col, *s2 = col + sw;
            memset(col, 0, 2 * sw * sizeof(double));
            for (int j = 0; j < m->th; j++) {
                const uint8_t *row = s + (size_t)j * m->w;
                for (int k = 0; k < sw; k++) {
                    int z = row[k];
                    s0[k] += z;
                    s2[k] += z * z;
                }
            }
            for (int j = 0; j < v; j++) {
                double a0 = 0, a2 = 0;
                for (int k = 0; k < m->tw; k++) {
                    a0 += s0[k];
                    a2 += s2[k];
                }
                for (int k = 0; k < u; k++) {
                    int i = j * u + k;
                    r[i].dc += a0 * m->mean[c];
                    r[i].win2 += a0 * a0;
                    r[i].raw2 += a2;
                    if (k + 1 < u) {
                        a0 += s0[k + m->tw] - s0[k];
                        a2 += s2[k + m->tw] - s2[k];
                    }
                }
                if (j + 1 < v) {
                    const uint8_t *row = s + (size_t)j * m->w, *next = row + (size_t)m->th * m->w;
                    for (int k = 0; k < sw; k++) {
                        int d = next[k] - row[k];
                        s0[k] += d;
                        s2[k] += d * (next[k] + row[k]);
                    }
                }
            }
#endif
        }
        for (int j = 0; j < v; j++)
            for (int k = 0; k < u; k++) {
                F(Moment) z = r[j * u + k];
                float score;
#if MASKED
                float den = sqrtf(z.s2 + z.sub) * (float)m->norm;
                score = mask_ratio(z.dot - z.adjust, den, (size_t)(y + j) * m->nx + x + k,
                                   (size_t)m->nx * m->ny);
                if (!isfinite(score))
                    score = -1;
#else
                double e = fmax(z.raw2 - z.win2 * m->inv, 0),
                       d = e <= fmin(.5, 10 * FLT_EPSILON * z.raw2) ? 0 : sqrt(e) * m->norm;
                double num = z.dot - z.dc;
                score = fabs(num) < d ? (float)(num / d)
                                      : (fabs(num) < 1.125 * d ? (num > 0 ? 1 : -1) : 0);
#endif
                m->scores[(size_t)(y + j) * m->nx + x + k] = score;
            }
    }
done:
    free(real);
    free(arena);
    free(r);
    free(plane);
    free(col);
    return NULL;
}
static int F(run)(Matcher *m) {
    int ok = 0, w = m->fw, h = m->fh, e = w > h ? w : h;
    F(Engine) p = {.m = m, .pitch = w / 2 + 1};
    p.nf = (size_t)p.pitch * h;
    T *real = malloc((size_t)w * h * sizeof(T));
    Z *mem = malloc((size_t)2 * e * sizeof(Z));
    if (!real || !mem || !F(plan)(&p.x, w) || !F(plan)(&p.y, h))
        goto done;
    for (int c = 0; c < m->cn + MASKED; c++) {
        int used = 0;
        for (int j = 0; j < m->th; j++) {
            T *q = real + (size_t)j * w;
            for (int k = 0; k < m->tw; k++) {
                int i = j * m->tw + k;
#if MASKED
                float z = !m->mask[i] ? 0 : (c == m->cn ? 1 : m->tpl[c][i] - (float)m->mean[c]);
#else
                float z = m->tpl[c][i];
#endif
                q[k] = z;
                used |= (z != 0);
            }
            memset(q + m->tw, 0, (w - m->tw) * sizeof(T));
        }
        if (!used)
            continue;
        p.kernel[c] = malloc(p.nf * sizeof(Z));
        if (!p.kernel[c])
            goto done;
        F(fft2)(&p.x, &p.y, real, p.kernel[c], mem, mem + e, 0, m->th);
    }
    {
        int n = imin(m->tiles, WORKERS);
        size_t per = (size_t)w * h * (sizeof(T) + sizeof(Z)) +
                     (size_t)m->bw * m->bh * (sizeof(F(Moment)) + sizeof(float));
        while (n > 1 && per * n > 128u * 1024 * 1024)
            n--;
        pthread_t threads[WORKERS];
        int started[WORKERS] = {0};
        F(Job) jobs[WORKERS];
        for (int i = 0; i < n; i++) {
            jobs[i] = (F(Job)){&p, i, n, 0};
            if (i)
                started[i] = !pthread_create(&threads[i], NULL, F(worker), &jobs[i]);
        }
        for (int i = 0; i < n; i++)
            if (!started[i])
                F(worker)(&jobs[i]);
        ok = 1;
        for (int i = 0; i < n; i++) {
            if (started[i])
                pthread_join(threads[i], NULL);
            ok &= jobs[i].ok;
        }
    }
done:
    free(real);
    free(mem);
    for (int c = 0; c < 5; c++)
        free(p.kernel[c]);
    F(drop)(&p.x);
    F(drop)(&p.y);
    return ok;
}
