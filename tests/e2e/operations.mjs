import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { writeFileSync } from 'node:fs'
import { createHash, randomUUID } from 'node:crypto'
import { setTimeout as sleep } from 'node:timers/promises'

const origin = process.env.JUDGE_E2E_ORIGIN
const prometheus = `http://127.0.0.1:${process.env.JUDGE_PROMETHEUS_PORT}`
const apiOrigin = `http://127.0.0.1:${process.env.JUDGE_HTTP_PORT}`
const echo = '#include <iostream>\nint main(){ std::cout << std::cin.rdbuf(); }'
const terminal = new Set(['finished', 'failed', 'cancelled'])
let cookie

async function request(path, { method = 'GET', body, key, status = 200, token } = {}) {
  const headers = {}
  if (token) headers.Authorization = `Bearer ${token}`
  else if (cookie) headers.Cookie = cookie
  if (body) headers['Content-Type'] = 'application/json'
  if (key) headers['Idempotency-Key'] = key
  const response = await fetch(`${origin}/api${path}`, {
    method, headers, body: body && JSON.stringify(body), signal: AbortSignal.timeout(8000),
  })
  if (status !== undefined) assert.equal(response.status, status, `${method} ${path}`)
  return response
}

async function poll(label, check, timeout = 45_000) {
  const deadline = performance.now() + timeout
  let failure
  while (performance.now() < deadline) {
    try {
      const result = await check()
      if (result) return result
    } catch (error) { failure = error }
    await sleep(250)
  }
  throw new Error(label, { cause: failure })
}

function compose(...args) {
  execFileSync('docker', ['compose', ...args], { stdio: 'inherit' })
}

function sql(query) {
  return execFileSync('docker', ['compose', 'exec', '-T', 'postgres', 'psql',
    '-X', '-qAt', '-v', 'ON_ERROR_STOP=1', '-U', 'judge_admin', '-d', 'judgerigid', '-c', query], { encoding: 'utf8' }).trim()
}

async function login(email) {
  const session = await request('/sessions', {
    method: 'POST', status: 201, body: { email, password: 'judge-fixture-password' },
  })
  cookie = session.headers.get('set-cookie').split(';')[0]
}

async function submit(source = echo, task = 'e2e-echo', token) {
  const response = await request('/submissions', {
    method: 'POST', status: 202, key: randomUUID(), token,
    body: { task_slug: task, source_code: `${source}\n// ${randomUUID()}` },
  })
  return (await response.json()).id
}

async function read(id) {
  return (await request(`/submissions/${id}`)).json()
}

async function expectAccepted(id, timeout = 45_000) {
  let last
  try {
    const done = await poll(`terminal submission ${id}`, async () => {
      last = await read(id)
      return terminal.has(last.status) && last
    }, timeout)
    assert.equal(done.verdict, 'accepted')
    return done
  } catch (error) {
    throw new Error(`Submission ${id}: ${last?.phase ?? last?.status ?? 'unknown'} ${last?.queue_reason ?? ''}`, { cause: error })
  }
}

async function metrics() {
  const response = await fetch(`${apiOrigin}/metrics`, { signal: AbortSignal.timeout(5000) })
  assert.equal(response.status, 200)
  return response.text()
}

async function activeAlert() {
  const response = await fetch(`${prometheus}/api/v1/alerts`, { signal: AbortSignal.timeout(5000) })
  assert.equal(response.status, 200)
  return (await response.json()).data.alerts.some(alert =>
    alert.labels.alertname === 'JudgeQueueStalled' && alert.state === 'firing')
}

async function recovery() {
  await login('student@example.test')
  const wrongID = await submit('int main() {}')
  const done = await poll('wrong answer result', async () => {
    const item = await read(wrongID)
    return terminal.has(item.status) && item
  })
  assert.equal(done.verdict, 'wrong_answer')
  assert.equal(done.tests[0].public_input, 'hello')
  assert.equal(done.tests[1].public_input, undefined)
  assert.equal(done.tests[1].public_expected_output, undefined)
  assert.ok(!JSON.stringify(done).includes('private fixture text'))
  await request('/admin/tasks/e2e-echo', { status: 404 })
  await request('/metrics', { status: 404 })
  console.log('Public API exposes only the published example')

  compose('stop', 'kafka')
  const beforeKafka = await submit()
  const paused = await read(beforeKafka)
  assert.equal(paused.phase, 'waiting')
  assert.equal(paused.queue_reason, 'awaiting_publish')
  assert.match(beforeKafka, /^[a-f0-9-]{36}$/)
  assert.equal(sql(`select published_at is null from outbox_events where submission_id = '${beforeKafka}'`), 't')
  compose('start', '--wait', '--wait-timeout', '90', 'kafka')
  await expectAccepted(beforeKafka, 90_000)
  console.log('Kafka outage preserved and later delivered the submission')

  compose('stop', 'worker')
  await request('/health/ready', { status: 204 })
  const cancelled = await submit()
  await poll('unavailable worker in submission API', async () => (await read(cancelled)).queue_reason === 'worker_unavailable')
  await request(`/submissions/${cancelled}/cancel`, { method: 'POST', status: 204 })
  assert.equal((await read(cancelled)).status, 'cancelled')
  const queued = await submit()
  await poll('stalled queue alert firing', activeAlert, 150_000)
  await poll('Alertmanager delivered the stalled queue notification', async () => {
    const response = await fetch(`http://127.0.0.1:${process.env.JUDGE_E2E_MAIL_PORT}/alerts`)
    return (await response.json()).JudgeQueueStalled === 'firing'
  })
  await request('/health/ready', { status: 204 })
  console.log('Ready API, stalled-worker alert firing, queued cancellation confirmed')
  compose('start', 'worker')
  await expectAccepted(queued)
  await poll('stalled queue alert resolved', async () => !await activeAlert())

  const beforeDB = await submit('#include <unistd.h>\n' + echo.replace('std::cout', 'sleep(2); std::cout'))
  await poll('test execution before database outage', async () => (await read(beforeDB)).phase === 'testing')
  compose('stop', 'postgres')
  await poll('database outage readiness', async () => (await request('/health/ready', { status: 503 })).status === 503)
  // Give the running attempt time to observe the outage before bringing the database back.
  await sleep(2500)
  compose('start', '--wait', '--wait-timeout', '90', 'postgres')
  await poll('database recovered', async () => (await request('/health/ready', { status: 204 })).status === 204)
  await expectAccepted(beforeDB, 90_000)
  assert.match(beforeDB, /^[a-f0-9-]{36}$/)
  assert.ok(Number(sql(`select count(*) from submission_attempts where submission_id = '${beforeDB}'`)) >= 2)
  assert.equal((await read(cancelled)).status, 'cancelled')
  console.log('PostgreSQL outage interrupted a running attempt and a later attempt completed after recovery')

  const long = await submit('#include <unistd.h>\n' + echo.replace('std::cout', 'sleep(2); std::cout'), 'e2e-long')
  const graded = await expectAccepted(long)
  assert.equal(graded.passed_tests, 6)
  console.log('Six passing two-second tests accepted without a false TLE')

  assert.equal(sql(`
    select count(*) from pg_roles where rolname in ('judge_api','judge_relay','judge_worker','judge_maintenance')
      and rolcanlogin and not (rolsuper or rolcreatedb or rolcreaterole or rolreplication or rolbypassrls)
  `), '4')
  assert.equal(sql("select has_table_privilege('judge_worker','users','SELECT')"), 'f')
  assert.equal(sql("select has_schema_privilege('judge_api','public','CREATE')"), 'f')
  assert.equal(sql("select has_table_privilege('judge_relay','submissions','DELETE')"), 'f')
  console.log('Runtime PostgreSQL roles have bounded privileges')
  sql(`insert into submissions (user_id, task_version_id, execution_profile_id, source_code,
        source_sha256, status, created_at, finished_at)
      select u.id, t.published_version_id, ep.id, 'stale fixture', sha256('stale fixture'::bytea),
        'cancelled', now()-interval '2 years', now()-interval '2 years'
      from users u cross join tasks t cross join execution_profiles ep
      where u.email='other-reviewer@example.test' and t.slug='e2e-echo' and ep.profile_key='cpp23-nsjail-v1'`)
  const retainedFixture = "select count(*) from submissions where source_sha256=sha256('stale fixture'::bytea)"
  assert.equal(sql(retainedFixture), '1')
  compose('--profile', 'retention', 'run', '--rm', '--no-deps', 'retention', 'preview')
  assert.equal(sql(retainedFixture), '1')
  compose('--profile', 'retention', 'run', '--rm', '--no-deps', 'retention', 'apply')
  assert.equal(sql(retainedFixture), '0')
  assert.equal(sql("select count(*) from users where email='other-reviewer@example.test'"), '1')
  console.log('Retention role pruned the inactive submission and preserved its account')


  compose('stop', 'worker')
  const replay = await submit()
  assert.match(replay, /^[a-f0-9-]{36}$/)
  await poll('published but not dispatched before backup', () =>
    sql(`select e.published_at is not null and s.dispatched_at is null
         from outbox_events e join submissions s on s.id=e.submission_id where s.id='${replay}'`) === 't')
  writeFileSync(process.env.JUDGE_RESTORE_SUBMISSION_FILE, replay)

}

async function load() {
  await poll('empty queue and available worker', async () => {
    const snapshot = await metrics()
    return /^judgerigid_queue_length 0$/m.test(snapshot) && /^judgerigid_workers_available [1-9]/m.test(snapshot)
  })
  const users = Number(process.env.JUDGE_LOAD_USERS ?? 4)
  const perUser = Number(process.env.JUDGE_LOAD_COUNT ?? 10)
  assert.ok(Number.isInteger(users) && users >= 1 && users <= 16, 'JUDGE_LOAD_USERS must be 1–16')
  assert.ok(Number.isInteger(perUser) && perUser >= 2 && perUser <= 10, 'JUDGE_LOAD_COUNT must be 2–10 per user')
  const tokens = Array.from({ length: users }, () => randomUUID())
  const rows = tokens.map((token, index) => {
    const hash = createHash('sha256').update(token).digest('hex')
    return `('load${index}', 'load${index}@example.test', '${hash}')`
  }).join(', ')
  sql(`with fixture(nick, email, hash) as (values ${rows}),
            created as (insert into users(username,email,password_hash)
              select nick,email,'fixture' from fixture returning id,email)
       insert into user_sessions(user_id, token_hash, expires_at)
       select created.id, decode(fixture.hash,'hex'), now()+interval '1 hour' from created join fixture using(email)`)
  const started = performance.now()
  const requests = tokens.flatMap((token, user) => Array.from({ length: perUser }, (_, sample) => {
    const extended = (user + sample) % 2 !== 0
    return submit(echo, extended ? 'e2e-long' : 'e2e-echo', token)
  }))
  const ids = await Promise.all(requests)
  const submittedAt = performance.now()
  assert.ok(ids.every(id => /^[a-f0-9-]{36}$/.test(id)))
  const idsSQL = ids.map(id => `'${id}'`).join(',')
  const completion = await poll('all load submissions finished', () => {
    const snapshot = JSON.parse(sql(`select json_build_object(
      'accepted', count(*) filter (where verdict='accepted'),
      'failed', count(*) filter (where status in ('failed','cancelled') or (status='finished' and verdict <> 'accepted'))
    ) from submissions where id in (${idsSQL})`))
    return snapshot.failed || snapshot.accepted === ids.length ? snapshot : null
  }, 180_000)
  assert.equal(completion.failed, 0, 'Load submits must produce accepted verdicts')
  const finishedAt = performance.now()
  const count = ids.length
  const query = `
    with timings as (
      select extract(epoch from a.started_at - s.created_at)*1000 as wait,
             extract(epoch from a.finished_at - a.started_at)*1000 as judge,
             extract(epoch from a.finished_at - a.tests_started_at)*1000 as tests,
             compile_time_ms as compile
      from submissions s join submission_attempts a on a.id=s.current_attempt_id
      where s.id in (${idsSQL})
    ), phases as (
      select 'queue' as stage, wait as ms from timings union all
      select 'judging', judge from timings union all
      select 'compiling', compile from timings union all
      select 'testing', tests from timings
    )
    select jsonb_object_agg(stage, report) from (
      select stage, jsonb_build_object('n', count(ms),
        'p50_ms', round((percentile_cont(0.5) within group (order by ms))::numeric, 1),
        'p95_ms', round((percentile_cont(0.95) within group (order by ms))::numeric, 1),
        'p99_ms', round((percentile_cont(0.99) within group (order by ms))::numeric, 1)) as report
      from phases group by stage
    ) as reports`
  const report = JSON.parse(sql(query))
  assert.ok(Object.values(report).every(stage => stage.n === count))
  console.log(JSON.stringify({
    submissions: count, users, slots: Number(process.env.JUDGE_WORKER_SLOTS ?? 1),
    throughput_per_second: Number((1000 * count / (finishedAt - started)).toFixed(2)),
    drain_ms: Math.round(finishedAt - submittedAt), ...report,
  }, null, 2))
}

switch (process.argv[2]) {
case 'load': await load(); break
case 'recovery': await recovery(); break
default: throw new Error('Expected load or recovery')
}
