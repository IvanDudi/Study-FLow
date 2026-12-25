// Run after build.sh. Exercise the browser driver, templates and the actual
// compiled application without any Google credentials or personal databases.
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
globalThis.crypto ||= require("node:crypto").webcrypto;
require("./dist/wasm_exec.js");
const initSqlJs = require("sql.js");

async function smoke() {
  const SQL = await initSqlJs();
  global.studyDB = new SQL.Database();
  studyDB.run("PRAGMA foreign_keys=ON");
  global.studyZone = "Europe/Moscow";
  global.studyGoogle = true;
  global.studyLegacy = JSON.stringify({
    tasks: [{Title:"Старый план", Deadline:"2035-02-01T10:00:00Z", Remaining:40}],
    windows: [{Start:"2035-01-30T14:00:00Z",End:"2035-01-30T15:00:00Z"}]
  });
  // Go uses Node sockets when it detects node. Emulate the browser fetch
  // transport with a local Classroom fixture, and reject any other endpoint.
  const nodeProcess = global.process;
  const course = {id:"13",name:"Экономика"};
  const work = {id:"77",title:"Проект из Classroom",dueDate:{year:2031,month:12,day:7}};
  const endpoints = new Map([
    ["/v1/courses",{courses:[course]}],
    ["/v1/courses/13",course],
    ["/v1/courses/13/courseWork",{courseWork:[work]}],
    ["/v1/courses/13/courseWork/77",work],
    ["/v1/courses/13/courseWork/-/studentSubmissions",{studentSubmissions:[]}]
  ]);
  global.fetch = async (target, options) => {
    const url = new URL(target);
    assert.equal(url.origin, "https://classroom.googleapis.com");
    assert.equal(options.headers.get("Authorization"), "Bearer example");
    assert.ok(endpoints.has(url.pathname), url.pathname);
    return Response.json(endpoints.get(url.pathname));
  };
  global.process = Object.create(nodeProcess, { argv0: {value:"browser"} });
  const go = new Go();
  const bytes = fs.readFileSync(path.join(__dirname, "dist/planner.wasm"));
  const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
  await new Promise((resolve, reject) => {
    global.studyReady = error => error ? reject(Error(error)) : resolve();
    go.run(instance).catch(reject);
  });
  global.process = nodeProcess;
  async function send(method, route, fields, status) {
    const body = new URLSearchParams(fields).toString();
    const res = await new Promise(resolve => studyRequest(method, route, body, "example", resolve));
    assert.equal(res.status, status, route + " " + res.status + " " + res.html.slice(0, 130));
    return res.html;
  }
  const get = route => send("GET", route, {}, 200);
  const post = (revision, data, route="/change", status=303) =>
    send("POST", route, { revision, ...data }, status);
  const first = await get("/");
  assert.match(first, /Старый план/);
  const task = { action:"save-task", title:"Новая задача", deadline:"20/12/2030 20:00", minutes:90 };
  await post(0, task);
  await post(0, task, "/change", 409);
  await post(1, {action:"save-window", start:"20/12/2030 17:00",end:"20/12/2030 18:00"});
  const page = await get("/?view=week&date=2030-12-20");
  assert.match(page, /17:00–18:00/);
  const pin = page.match(/<form[^>]*>[^]*?<\/form>/g).find(form=>form.includes('value="pin-block"'));
  const values = Object.fromEntries([...pin.matchAll(/name="(\w+)" value="([^"]*)"/g)].map(m=>[m[1],m[2]]));
  await post(2, values);
  await post(3, {action:"complete",plan_now:values.plan_now});
  await post(4, {action:"save-weekly",weekday:2,from_date:"01/12/2030",until_date:"31/12/2030",start_time:"14:00",end_time:"15:00"});
  await post(5, {scenario:"window",start:"13/12/2030 12:00",end:"13/12/2030 14:00"}, "/preview", 200);
  await post(5, {titles:"Физика\nХимия\nХимия",minutes:15,deadline:task.deadline}, "/import/list");
  assert.match(await get("/?mode=calendar&view=week&date=2030-12-20"), /Новая задача/);
  assert.match(await get("/report?date=2030-12-20"), /Новая задача/);
  const classroom = await get("/classroom");
  assert.ok(classroom.includes(work.title),classroom.slice(0,1700));
  await send("POST","/classroom/import",{course:"13",work:"77",minutes:40},303);
  assert.ok((await get("/")).includes(work.title));
  const copy = new SQL.Database(studyDB.export());
  assert.equal(copy.exec("SELECT count(*) FROM tasks")[0].values[0][0], 5);
  assert.equal(copy.exec("PRAGMA integrity_check")[0].values[0][0], "ok");
  copy.close();
  console.log("WebAssembly: migration, tasks, conflict, blocks, recurrence, preview, list, calendar, weekly report and snapshot passed.");
}
smoke().then(()=>process.exit(0)).catch(e=>{ console.error(e);process.exit(1); });
