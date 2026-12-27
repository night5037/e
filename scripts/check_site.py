"""Run against the standalone local website with Python Playwright and Chromium."""

import os

from playwright.sync_api import expect, sync_playwright


with sync_playwright() as p:
    browser = p.chromium.launch(executable_path=os.environ.get("CHROMIUM"))
    page = browser.new_page(viewport={"width": 1360, "height": 980})
    errors = []
    page.on("pageerror", lambda error: errors.append(str(error)))
    page.goto("http://127.0.0.1:38090/")
    page.wait_for_selector("#results article")
    page.keyboard.press("Tab")
    expect(page.locator(".skip")).to_be_focused()
    page.keyboard.press("Enter")
    expect(page.locator("#main")).to_be_focused()
    page.keyboard.press("Tab")
    page.keyboard.press("Enter")
    page.keyboard.press("Tab")
    expect(page.locator("#query")).to_be_focused()

    expect(page.locator("#total")).to_have_text("195")
    page.select_option("#scope", "desktop")
    expect(page.locator("#total")).to_have_text("24")
    page.select_option("#scope", "all")
    expect(page.locator("#total")).to_have_text("219")
    page.select_option("#scope", "live")
    page.fill("#searchLore", "flight")
    expect(page.locator("#lore article")).to_have_count(3)
    page.select_option("#archiveFilter", "term")
    page.fill("#searchLore", "gyatt")
    expect(page.locator("#lore h3").first).to_have_text("gyatt")
    page.select_option("#provider", "Twitch archive")
    page.fill("#emoteFilter", "yourra1huh")
    expect(page.locator("#names button")).to_have_count(1)
    page.fill("#query", "-ogcheck")
    expect(page.locator("#results h3")).to_have_text("-yrgtrivia")
    page.fill("#query", "")
    page.select_option("#category", "AI")
    expect(page.locator("#results article")).to_have_count(7)
    page.select_option("#category", "")
    page.click("#next")
    expect(page.locator("#page")).to_contain_text("2 /")
    for width in [320, 375, 768, 1024, 1440]:
        page.set_viewport_size({"width": width, "height": 850})
        assert page.evaluate("document.body.scrollWidth<=innerWidth"), width
        assert page.evaluate("""Array.from(document.querySelectorAll('button, input, select, a'))
            .every(e => e.getAttribute('aria-label') || e.textContent.trim())""")
    assert not errors, errors
    browser.close()
    print("Keyboard, filters, accessible names and layout checks passed.")
