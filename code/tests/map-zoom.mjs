import { chromium } from 'playwright-core';
import { chromium_exe } from './_playwright-exe.mjs';
import assert from 'node:assert/strict';

const browser = await chromium.launch({ executablePath: chromium_exe(), headless: true });
try {
    for (const width of [390, 768, 1280]) {
        const page = await browser.newPage({ viewport: { width, height: 844 }, hasTouch: true });
        const errors = [];
        page.on('pageerror', (e) => errors.push(e.message));
        // Separate camera motion from tile server latency.
        await page.route('**/appmaptile?*', (r) => r.fulfill({
            contentType: 'image/svg+xml', body: '<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256"><rect width="256" height="256" fill="beige"/></svg>',
        }));
        await page.goto((process.env.LB_BASE || 'http://localhost:8095') + '/search', { waitUntil: 'networkidle' });
        await page.waitForSelector('.tmap-tile.loaded');
        const map = page.locator('.tmap');
        const zoom = () => map.evaluate(el => {
            const layer = [...el.querySelectorAll('.tmap-tiles')].at(-1);
            const native = Number(new URL(layer.querySelector('img').src).searchParams.get('z'));
            return native + Math.log2(new DOMMatrix(layer.style.transform).a);
        });
        const start = await zoom();
        const samples = await map.evaluate(async el => {
            el.dispatchEvent(new WheelEvent('wheel', { deltaY: -100, clientX: 150, clientY: 250, bubbles: true }));
            const values = new Set();
            for (let i = 0; i < 12; i++) {
                await new Promise(requestAnimationFrame);
                values.add(el.querySelector('.tmap-tiles').style.transform);
            }
            return values.size;
        });
        assert(samples >= 4, 'wheel must animate over multiple frames');
        await page.waitForTimeout(550);
        const wheel = await zoom();
        assert(Math.abs(wheel - start - 0.3125) < 0.001, 'wheel must preserve fractional zoom');
        const pair = await map.evaluate(el => {
            for (let y = 190; y <= 410; y += 20) {
                for (let x = 25; x < innerWidth - 170; x += 20) {
                    if ([x, x + 120].every(a => document.elementFromPoint(a, y) === el.querySelector('.tmap-tiles'))) return { x, y };
                }
            }
        });
        assert(pair, 'free map surface');
        const session = await page.context().newCDPSession(page);
        const touch = (type, gap) => session.send('Input.dispatchTouchEvent', {
            type, touchPoints: gap ? [0, gap].map((dx, id) => ({ id, x: pair.x + dx, y: pair.y })) : [],
        });
        await touch('touchStart', 120);
        await touch('touchMove', 144);
        await touch('touchEnd', 0);
        await page.waitForTimeout(250);
        const pinch = await zoom();
        assert(Math.abs(pinch - wheel - Math.log2(1.2)) < 0.005, '20% pinch must scale by 1.2 without snapping');
        assert.equal(await page.locator('.tmap-tiles').count(), 1);
        const anchored = await map.evaluate(async el => {
            const pin = [...el.querySelectorAll('.tmap-pin')].find(p => {
                const x = parseFloat(p.style.left);
                const y = parseFloat(p.style.top);
                return x > 0 && x < el.clientWidth && y > 0 && y < el.clientHeight;
            });
            const x = parseFloat(pin.style.left);
            const y = parseFloat(pin.style.top);
            const box = el.getBoundingClientRect();
            el.dispatchEvent(new MouseEvent('dblclick', {clientX: x + box.left, clientY: y + box.top, bubbles: true}));
            await new Promise(resolve => setTimeout(resolve, 650));
            return Math.hypot(parseFloat(pin.style.left) - x, parseFloat(pin.style.top) - y);
        });
        assert(anchored < 2, 'anchor must remain within rounding tolerance');
        assert(Math.abs(await zoom() - pinch - 1) < 0.001);
        assert.deepEqual(errors, []);
        console.log(width, { start, samples, wheel, pinch });
        await page.close();
    }
} finally {
    await browser.close();
}
