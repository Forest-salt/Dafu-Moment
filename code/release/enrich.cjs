/** Only for a fresh, local demo seed. Never edit submissions or generate ratings. */
const mysql = require('mysql2/promise');
const fs = require('node:fs');
const words = { taste: '口味', price: '性价比', portion: '分量', package: '包装', delivery: '配送', env: '环境', queue: '排队体验' };

function seedTexts() {
    const all = new Set();
    for (const f of ['seed', 'seed-beta-gaps']) {
        const src = fs.readFileSync(__dirname + '/src/seed/' + f + '.js', 'utf8');
        for (const list of src.matchAll(/const (?:GOOD_TEXTS|BAD_TEXTS|MID_TEXTS|texts) = \[([\s\S]*?)\];/g)) {
            for (const line of list[1].matchAll(/'([^']+)'/g)) all.add(line[1]);
        }
    }
    return all;
}

function describe(row) {
    const scores = typeof row.dimension_scores === 'string' ? JSON.parse(row.dimension_scores) : row.dimension_scores;
    const entries = Object.entries(scores).filter(([key]) => words[key]).sort((a,b) => b[1]-a[1]);
    const [first, last] = [entries[0], entries[entries.length-1]];
    const subject = row.dish || row.station;
    const details = entries.map(([k,v]) => words[k] + v + '分').join('、');
    const lead = first[1] === last[1] ? '各项表现均衡' : words[first[0]] + '相对突出，' + words[last[0]] + '得分较低';
    return '【演示评分】' + subject + ' · ' + lead + '。' + details + '。';
}
async function run() {
    const env = process.env;
    const db = await mysql.createConnection({ host: env.DB_HOST, user: env.DB_USER, password: env.DB_PASSWORD, database: env.DB_NAME });
    const apply = process.argv.includes('--apply');
    try {
        await db.beginTransaction();
        const [rows] = await db.query(`
          SELECT r.id,r.user_id,r.content,r.dimension_scores,d.name dish,s.name station,s.id sid,d.id did
          FROM review r LEFT JOIN dish d ON r.subject_type=0 AND d.id=r.subject_id
          JOIN station s ON s.id=IF(r.subject_type=0,d.station_id,r.subject_id)
          WHERE r.id<=534 AND r.status=0 ORDER BY r.id FOR UPDATE`);
        const originals = seedTexts();
        const already = rows.filter(r => r.content === describe(r)).length;
        if (rows.length!==533 || rows.some(r => r.user_id>15 || (!originals.has(r.content) && r.content!==describe(r)))) {
            throw Error('Demo snapshot mismatch. No updates applied.');
        }
        // Restore truncated flavor names using the audited image-source manifest.
        const names = [[84,"（银粟芝士","银粟之誓炸鸡"],[85,"黑胡椒蛋黄","黑胡椒蛋黄炸鸡"],[86,"鲜橙琥珀","鲜橙琥珀炸鸡"],[87,"牧场酱","牧场酱炸鸡"],[88,"蜂蜜山葵）炸鸡","蜂蜜山葵炸鸡"]];
        for (const [id, original, corrected] of names) {
            const [res] = await db.execute("UPDATE dish d JOIN station s ON d.station_id=s.id SET d.name=? WHERE d.id=? AND d.name=? AND s.name=?", [corrected, id, original, '焦焦牧场·鲜牛奶炸鸡']);
            if (res.affectedRows) {
                for (const row of rows.filter(r=>r.did===id)) row.dish=corrected;
            }
        }
        const [matches] = await db.query(`
          SELECT a.id,b.cover_object_key img FROM dish a
          JOIN station sa ON sa.id=a.station_id JOIN canteen ca ON ca.id=sa.canteen_id
          JOIN canteen cb ON ca.name=CONCAT(cb.name,'（外卖）')
          JOIN station sb ON sb.canteen_id=cb.id JOIN dish b ON b.station_id=sb.id AND b.name=a.name
          WHERE a.id<=184 AND b.id<=158 AND a.cover_object_key LIKE 'preset:%' AND b.cover_object_key LIKE 'cover/%'`);
        if (new Set(matches.map(m=>m.id)).size!==matches.length) throw Error('Ambiguous image');
        for (const m of matches) await db.execute('UPDATE dish SET cover_object_key=? WHERE id=? AND cover_object_key LIKE "preset:%"', [m.img,m.id]);
        const [dishes]=await db.query('SELECT id,station_id,cover_object_key img FROM dish WHERE id<=184 ORDER BY id');
        if (dishes.length!==184 || dishes.some(d=>!d.img?.startsWith('cover/'))) throw Error('Incomplete dish image set');
        const [stations]=await db.query('SELECT id,cover_object_key img FROM station WHERE id<=78');
        for(const s of stations){
            const match=dishes.find(d=>d.station_id===s.id);
            if(match && s.img?.startsWith('preset:'))await db.execute('UPDATE station SET cover_object_key=? WHERE id=? AND cover_object_key=?',[match.img,s.id,s.img]);
        }
        const [images]=await db.query('SELECT id,review_id,object_key FROM review_image WHERE id<=1065 AND status=0 ORDER BY id');
        let corrected=0;
        for(const r of rows){
            const text=describe(r);
            if (text===r.content) continue;
            await db.execute('UPDATE review SET content=? WHERE id=? AND content=?',[text,r.id,r.content]);
            const keys=r.did ? dishes.filter(d=>d.id===r.did) : dishes.filter(d=>d.station_id===r.sid);
            const fallback=stations.find(s=>s.id===r.sid)?.img;
            const photos=images.filter(i=>i.review_id===r.id);
            for(const [i,photo] of photos.entries()){
                const key=keys.length ? keys[i%keys.length].img : fallback;
                if(!key || photo.object_key===key)continue;
                await db.execute('UPDATE review_image SET object_key=? WHERE id=? AND review_id=? AND object_key=?',[key,photo.id,r.id,photo.object_key]);
                corrected++;
            }
        }
        console.log(JSON.stringify({apply, reviews:rows.length-already, matchedCovers:matches.length, corrected}));
        if (apply) await db.commit(); else await db.rollback();
    } catch (err) {
        await db.rollback();
        console.error(err.code || (err.message.startsWith('Demo') ? err.message : 'Seed audit failed'));
        process.exitCode=1;
    } finally { await db.end(); }
}
run().catch(()=>{console.error('Cannot connect to local seed database');process.exitCode=1;});
