import { expect, test } from '@playwright/test'
import { execFileSync } from 'node:child_process'
import { join } from 'node:path'

const email = 'student@example.test'
const password = 'judge-fixture-password'
const task = 'Проверочная задача'

test('ученик регистрируется, отправляет решение и видит вердикт в истории', async ({ page }) => {
  await page.goto('/', { waitUntil: 'domcontentloaded' })
  await page.getByRole('button', { name: 'Регистрация', exact: true }).click()
  await page.getByLabel('Электронная почта').fill(email)
  await page.getByLabel('Ник', { exact: true }).fill('Student_fixture')
  await page.getByRole('combobox', { name: 'Курс', exact: true }).selectOption('1')
  await page.getByRole('combobox', { name: 'Группа', exact: true }).selectOption({ label: 'E2E-1' })
  await page.getByLabel('Пароль', { exact: true }).fill(password)
  await page.getByRole('button', { name: 'Создать аккаунт' }).click()
  await expect(page.getByRole('heading', { name: 'Подтвердите почту' })).toBeVisible()
  const message = await fetch(`http://127.0.0.1:${process.env.JUDGE_E2E_MAIL_PORT}/?email=${encodeURIComponent(email)}`)
  expect(message.status).toBe(200)
  await page.getByLabel('Код из письма').fill(await message.text())
  await page.getByRole('button', { name: 'Подтвердить', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Подтвердите почту' })).toBeHidden()

  await page.getByPlaceholder('Поиск задач…').fill(task)
  await page.getByRole('option', { name: new RegExp(task) }).click()
  await expect(page.getByRole('heading', { name: task, exact: true })).toBeVisible()
  const editor = page.getByLabel('Код решения C++')
  const source = '#include <iostream>\nint main(){ std::cout << std::cin.rdbuf(); }'
  await editor.fill(source)
  await page.reload({ waitUntil: 'domcontentloaded' })
  await expect(editor).toHaveText(/std::cout << std::cin.rdbuf/)
  const session = await (await page.request.get('/api/sessions/current')).json()
  const draftKey = `judgerigid:draft:user:${session.user_id}:e2e-echo`
  await expect.poll(() => page.evaluate((key) => localStorage.getItem(key), draftKey)).toBe(source)
  await page.getByRole('button', { name: 'Отправить решение' }).click()
  const results = page.getByRole('region', { name: 'Результаты проверки' })
  await expect(results.getByRole('heading', { name: 'Принято' })).toBeVisible({ timeout: 25_000 })

  await page.getByRole('navigation', { name: 'Личное' }).getByRole('button', { name: 'Посылки' }).click()
  const resultRoute = /\/api\/submissions\/[0-9a-f-]{36}$/
  await page.route(resultRoute, route => route.abort('internetdisconnected'))
  await page.getByRole('button', { name: new RegExp(`${task} Принято`) }).click()
  await expect(page.getByRole('button', { name: 'Повторить проверку статуса' })).toBeVisible()
  await page.unroute(resultRoute)
  await page.evaluate(() => window.dispatchEvent(new Event('online')))
  await expect(results.getByRole('heading', { name: 'Принято' })).toBeVisible()

  execFileSync('docker', ['compose', 'exec', '-T', 'postgres', 'psql', '-X', '-q',
    '-v', 'ON_ERROR_STOP=1', '-U', 'judge_admin', '-d', 'judgerigid', '-c', `
      insert into submissions (user_id, task_version_id, execution_profile_id, group_id, source_code,
        source_sha256, status, verdict, finished_at)
      select base.user_id, base.task_version_id, base.execution_profile_id, base.group_id, 'fixture',
        sha256('fixture'::bytea), 'finished', 'accepted', now()
      from submissions base join users u on u.id=base.user_id
      cross join generate_series(1, 50)
      where u.email='student@example.test'
    `], { cwd: '..' })
  await page.reload({ waitUntil: 'domcontentloaded' })
  const historyRows = page.locator('.history-panel .collection-row')
  await expect(historyRows).toHaveCount(50)
  await page.getByRole('button', { name: 'Загрузить ещё' }).click()
  await expect(historyRows).toHaveCount(51)
})

test('панель требует mTLS и позволяет проверяющему менять состав своей группы', async ({ browser, page }) => {
  const origin = process.env.JUDGE_E2E_ADMIN
  const blocked = await page.goto(`${origin}/admin`)
  expect(blocked?.status()).toBe(403)

  const client = join(process.env.JUDGE_E2E_CERTS, 'client')
  const context = await browser.newContext({
    ignoreHTTPSErrors: true,
    viewport: { width: 390, height: 844 },
    clientCertificates: [{ origin, certPath: join(client, 'reviewer.pem'), keyPath: join(client, 'reviewer.key') }],
  })
  try {
    const staff = await context.newPage()
    await staff.goto(`${origin}/admin`)
    await staff.getByLabel('Электронная почта').fill('reviewer@example.test')
    await staff.getByLabel('Пароль', { exact: true }).fill(password)
    await staff.getByRole('button', { name: 'Войти в панель' }).click()
    await expect(staff.getByRole('heading', { name: 'Журнал посылок' })).toBeVisible()
    await staff.getByRole('button', { name: 'Группы', exact: true }).click()
    await expect(staff.getByRole('button', { name: /E2E-1/ })).toBeVisible()
    await expect(staff.getByRole('button', { name: /E2E-2/ })).toHaveCount(0)
    const roster = staff.getByRole('region', { name: 'Участники группы' })
    await roster.getByRole('button', { name: 'Добавить участника' }).click()
    await roster.getByLabel('Почта участника').fill('member@example.test')
    await roster.getByRole('button', { name: 'Добавить', exact: true }).click()
    await expect(roster.getByText('member@example.test', { exact: true })).toBeVisible()
    staff.once('dialog', dialog => dialog.accept())
    await roster.getByRole('button', { name: 'Исключить member@example.test' }).click()
    await expect(staff.getByText('Участник исключён из группы.', { exact: true })).toBeVisible()
    await expect(roster.getByRole('button', { name: 'Добавить участника' })).toBeVisible()
    await expect(roster.getByText('member@example.test', { exact: true })).toHaveCount(0)
    await staff.getByText('История группы', { exact: true }).click()
    await expect(staff.getByText(/^member@example\.test · /).first()).toBeVisible()
    expect(await staff.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390)

    const studentView = await context.newPage()
    await studentView.goto(process.env.JUDGE_E2E_ORIGIN, { waitUntil: 'domcontentloaded' })
    await studentView.getByRole('button', { name: 'Аккаунт', exact: true }).click()
    await expect(studentView.getByRole('link', { name: 'Панель проверяющего' })).toBeVisible()
  } finally {
    await context.close()
  }
})
