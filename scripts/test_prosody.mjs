import fs from 'node:fs';
import vm from 'node:vm';
const root = new URL('../', import.meta.url);
const page = fs.readFileSync(new URL('index.html', root), 'utf8').replace(/\r\n/g, '\n');
const tones = page.match(/const tones=.*?\nlet state=/s)[0].replace(/\nlet state=.*/, '');
const books = page.match(/const booksData=.*?\nconst indices=.*?\n/s)[0];
const engine = page.match(/const ci=\[[\s\S]*?\nfunction ancient\(\)\{[\s\S]*?\n\}\nlet mode=0/)[0].replace(/\nlet mode=0$/, '');
const tests = `
let mode=0,d={form:0};
const esc=s=>String(s);
const lines=t=>t.split(/[，。？！；,;!?\\n]+/).map(x=>x.replace(/[^\\p{Script=Han}]/gu,'')).filter(Boolean);
${engine}
const output=[];
function check(name,text,form,book=0,want=[],avoid=[]){
 d.form=form;d.body=text;mode=book;
 const html=ancient();
 const failed=want.filter(x=>!html.includes(x)).concat(avoid.filter(x=>html.includes(x)));
 output.push({name,ok:!failed.length,failed,summary:html.match(/<h3>(.*?)<\\/h3><small>(.*?)<\\/small>/s)?.slice(1),detail:html.match(/<div class="[^"]*red[^"]*"[^>]*>.*?<\\/div>/g)?.join(' | ')});
}
const ciExamples=ci.map((x,i)=>[x.name,x.example,i+5]);
for(const [name,text,form] of ciExamples)check('范词·'+name,text,form,1,['<h3>'+name],['class="note small red"','韵脚：','韵脚不在']);
check('范词·如梦令叠句','常记溪亭日暮，沉醉不知归路。兴尽晚回舟，误入藕花深处。争渡，行渡，惊起一滩鸥鹭。',7,1,['第 5、6 句应叠句']);
check('范词·清平乐换韵错','春归何处，寂寞无行路。若有人知春去处，唤取归来同住。春无踪迹谁知，除非问取黄鹂。百啭无人能解，因风飞过芙蓉。',9,1,['韵脚不在同一韵部']);
check('五绝·王之涣','白日依山尽，黄河入海流。欲穷千里目，更上一层楼。',0,0,['仄起首句不入韵','未见明显出格','流、楼']);
check('五律·王维','空山新雨后，天气晚来秋。明月松间照，清泉石上流。竹喧归浣女，莲动下渔舟。随意春芳歇，王孙自可留。',2,0,['平起首句不入韵','未见明显出格','秋、流、舟、留']);
check('七绝·王安石','京口瓜洲一水间，钟山只隔数重山。春风又绿江南岸，明月何时照我还。',1,0,['仄起首句入韵','未见明显出格','间、山、还']);
check('七律·杜甫','风急天高猿啸哀，渚清沙白鸟飞回。无边落木萧萧下，不尽长江滚滚来。万里悲秋常作客，百年多病独登台。艰难苦恨繁霜鬓，潦倒新停浊酒杯。',3,0,['仄起首句入韵','未见明显出格','哀、回、来、台、杯']);
check('五律·失粘失对','白日依山尽，黄河入海流。欲尽千里目，更上一层楼。',0,0,['失粘','失对']);
check('五绝·孤平','白日依山尽，碧河入海流。欲穷千里目，更上一层楼。',0,0,['孤平']);
check('五绝·本句自救','白日依山尽，碧河归海流。欲穷千里目，更上一层楼。',0,0,['本句自救']);
check('五绝·三平调','白日依山尽，黄河入海流。欲穷千里目，更上层楼游。',0,0,['三平调']);
check('五绝·出韵','白日依山尽，黄河入海归。欲穷千里目，更上一层楼。',0,0,['韵脚不在同一韵部']);
check('七绝·首句借韵','京口瓜洲一水钟，钟山只隔数重山。春风又绿江南岸，明月何时照我还。',1,0,['可能为首句借韵']);
check('五绝·可酌','白日依山尽，黄河入海流。欲穷千里目，更上一层楼。',0,0,['可酌与拗救提示']);
check('自由诗','早晨的风很轻',4,0,['自由诗']);
output
`;
const result = vm.runInNewContext(`${tones}\n${books}\n${tests}`, {process});
let failed = 0;
for (const row of result) {
  console.log(`${row.ok ? 'PASS' : 'FAIL'} ${row.name} ${row.failed?.length ? JSON.stringify(row.failed) : ''} ${row.summary?.join(' | ')} ${row.ok?'':row.detail||''}`);
  if (!row.ok) failed++;
}
process.exitCode = failed ? 1 : 0;
