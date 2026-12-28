import { test, expect, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";

const search = (page: Page) => page.getByLabel("Search tickets");
const rows = (page: Page) => page.locator(".ticket-row");
const draft = (page: Page) => page.getByLabel("Suggested reply draft");
const button = (page: Page, name: RegExp) => page.getByRole("button", { name });

test.beforeEach(async ({ page }) => {
  await page.goto("/");
  await expect(page.getByText("Go API connected")).toBeAttached();
});

test.describe("UI-01 search", () => {
  for (const [term, title] of [
    ["NORTHSTAR", "Production API"], ["tkt-2479", "SSO configuration"],
    ["Vertex Health", "Invoice shows"], ["configuration help", "SSO configuration"],
    ["TKT-2481", "Production API"],
  ]) {
    test(term, async ({ page }) => {
      await search(page).fill(term);
      await expect(rows(page)).toHaveCount(1);
      await expect(rows(page)).toContainText(title);
    });
  }

  test("recover from empty results", async ({ page }) => {
    await search(page).fill("missing-0000");
    await expect(page.getByText("No tickets found")).toBeVisible();
    await search(page).clear();
    await expect(rows(page).first()).toBeVisible();
  });

  for (const tag of ["Urgent", "Bug", "Billing"]) {
    test(tag, async ({ page }) => {
      await button(page, new RegExp("^" + tag)).click();
      await expect(rows(page).first()).toBeVisible();
      await expect(rows(page).filter({ hasNot: page.getByText(tag, { exact: true }) }).first()).toBeHidden();
    });
  }

  test("combine and reset filters", async ({ page }) => {
    await search(page).fill("Acme Studio");
    await button(page, /^Billing/).click();
    await expect(rows(page)).toHaveCount(0);
    await button(page, /^All$/).click();
    await expect(rows(page)).toContainText("SSO configuration");
  });
});

test.describe("UI-02 review", () => {
  for (const [company, category, greeting, channel] of [
    ["Northstar Labs", "Bug", "Maya", "Slack"],
    ["Acme Studio", "Technical", "Jordan", "Email"],
    ["Vertex Health", "Billing", "Priya", "Email"],
  ]) {
    test(company, async ({ page }) => {
      await rows(page).filter({ hasText: company }).click();
      await expect(page.locator(".analysis-grid")).toContainText(category);
      await expect(page.locator(".requester")).toContainText(channel);
      await expect(draft(page)).toHaveValue(new RegExp(greeting));
    });
  }

  test("restore original draft", async ({ page }) => {
    const original = await draft(page).inputValue();
    await draft(page).fill("edited");
    await button(page, /Regenerate/).click();
    await expect(draft(page)).toHaveValue(original);
  });

  test("switch clears unsent text", async ({ page }) => {
    await draft(page).fill("private edit");
    await rows(page).filter({ hasText: "Acme Studio" }).click();
    await expect(draft(page)).toHaveValue(/Jordan/);
  });
});

test.describe("UI-03 composer", () => {
  test.beforeEach(async ({ page }) => {
    await button(page, /New ticket/).click();
  });
  for (const label of ["Company", "Subject", "Customer message"]) {
    test("requires " + label, async ({ page }) => {
      for (const field of ["Company", "Subject", "Customer message"]) {
        if (field !== label) await page.getByLabel(field).fill("valid");
      }
      await button(page, /Create & analyze/).click();
      await expect(page.getByLabel(label)).toBeFocused();
    });
  }
  for (const close of [/Cancel/, /×/]) {
    test("discard via " + close, async ({ page }) => {
      await page.getByLabel("Company").fill("discard");
      await button(page, close).click();
      await expect(page.locator("form")).toBeHidden();
      await button(page, /New ticket/).click();
      await expect(page.getByLabel("Company")).toHaveValue("");
    });
  }
  test("server rejection preserves input", async ({ page }) => {
    await page.getByLabel("Company").fill("QA");
    await page.getByLabel("Subject").fill("s".repeat(241));
    await page.getByLabel("Customer message").fill("details");
    await button(page, /Create & analyze/).click();
    await expect(page.locator("form [role=alert]")).toContainText("too long");
    await expect(page.getByLabel("Customer message")).toHaveValue("details");
  });
});

for (const [message, category, priority] of [
  ["Production 503 outage", "Bug", "Urgent"],
  ["duplicate charge", "Billing", "High"],
  ["SSO setup", "Technical", "High"],
  ["please add dark mode", "Feature request", "Low"],
  ["how to invite", "How-to", "Low"],
]) {
  test("E2E " + category, async ({ page }) => {
    const subject = "Case " + randomUUID();
    if (category === "Bug") await search(page).fill("old-search");
    await button(page, /New ticket/).click();
    await page.getByLabel("Company").fill("QA");
    await page.getByLabel("Subject").fill(subject);
    await page.getByLabel("Customer message").fill(message);
    await button(page, /Create & analyze/).click();
    await expect(page.locator(".detail-scroll h2")).toHaveText(subject);
    await expect(rows(page).filter({ hasText: subject })).toBeVisible();
    await expect(page.locator(".analysis-grid")).toContainText(category);
    await expect(page.locator(".analysis-grid")).toContainText(priority);
    await expect(draft(page)).not.toHaveValue("");
    const reply = "Reviewed " + subject;
    await draft(page).fill(reply);
    await button(page, /Send reply/).click();
    await expect(button(page, /Resolved/)).toBeVisible();
    await page.reload();
    await expect(page.getByText("Go API connected")).toBeAttached();
    await search(page).fill(subject);
    await rows(page).click();
    await expect(draft(page)).toHaveValue(reply);
    await expect(button(page, /Resolved/)).toBeVisible();
  });
}
