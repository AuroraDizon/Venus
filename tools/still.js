// Takes the still picture of Venus out of web/gas.js: node tools/still.js VIOLET.png NATURAL.png   (then tools/planet.py with both)
const {chromium} = require('playwright'), http = require('http'), fs = require('fs'), path = require('path');
(async () => {
  const s = http.createServer((q, r) => { const js = q.url === '/gas.js'; r.setHeader('Content-Type', js ? 'text/javascript' : 'text/html'); r.end(js ? fs.readFileSync(path.join(__dirname, '../web/gas.js')) : '<canvas id=c style="width:1400px;height:1400px"></canvas><script type=module>import{gas}from"/gas.js";const c=document.getElementById("c"),g=gas(c,{most:1400});g.look({moves:false});window.take=t=>{g.look({moves:false,tint:t});g.at(40,4.3);return c.toDataURL()}</script>'); }).listen(0);
  const b = await chromium.launch({args: ['--use-angle=d3d11', '--ignore-gpu-blocklist']}), p = await b.newPage(); await p.goto('http://127.0.0.1:' + s.address().port); await p.waitForFunction(() => window.take);
  for (const [i, t] of ['#9a47ff', null].entries()) fs.writeFileSync(process.argv[2 + i], Buffer.from((await p.evaluate(t => take(t), t)).split(',')[1], 'base64')); await b.close(); s.close();
})();
