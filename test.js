const { chromium } = require('playwright');

(async () => {
  const url = process.argv[2];
  const browser = await chromium.launch();
  const page = await browser.newPage();

  let errors = [];

  page.on('console', msg => {
    if (msg.type() === 'error') {
      errors.push(msg.text());
    }
  });

  try {
    await page.goto(url, { timeout: 15000 });

    // Try clicking buttons
    const buttons = await page.$$('button');
    for (const btn of buttons) {
      try {
        await btn.click({ timeout: 2000 });
      } catch {
        errors.push("Button not clickable");
      }
    }

    // Try filling inputs
    const inputs = await page.$$('input[type="text"], input[type="email"]');
    for (const input of inputs) {
      try {
        await input.fill("test");
      } catch {
        errors.push("Input not accepting text");
      }
    }

  } catch (e) {
    errors.push(e.message);
  }

  console.log(errors.join("\n"));
  await browser.close();
})();
