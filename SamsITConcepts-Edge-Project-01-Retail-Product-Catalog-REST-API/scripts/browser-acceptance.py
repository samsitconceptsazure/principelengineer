#!/usr/bin/env python3
"""Optional real browser test. Run from repository root after starting the stack.
Install separately: python3 -m venv .venv; source .venv/bin/activate;
pip install playwright; python -m playwright install chromium.
Set BASE_URL for native Vite, or CHROMIUM_BIN for a compatible local Chromium.
"""
import os
import pathlib
import uuid
from playwright.sync_api import sync_playwright, expect
sku = "UI-" + uuid.uuid4().hex[:8].upper()
base = os.getenv("BASE_URL", "http://127.0.0.1:3000")
out = pathlib.Path("artifacts")
out.mkdir(exist_ok=True)
with sync_playwright() as p:
    options = {"headless": True}
    if os.getenv("CHROMIUM_BIN"):
        options["executable_path"] = os.environ["CHROMIUM_BIN"]
    browser = p.chromium.launch(**options)
    page = browser.new_page(viewport={"width": 1440, "height": 900})
    try:
        page.goto(base)
        expect(page.get_by_role("heading", name="Product catalog")).to_be_visible()
        expect(page.get_by_text("Premium basmati rice 5 kg")).to_be_visible()
        page.screenshot(path=out / "catalog-desktop.png", full_page=True)
        page.get_by_role("button", name="+ Add product").click()
        page.get_by_label("SKU", exact=True).fill(sku)
        page.get_by_label("Product name").fill("Browser acceptance product")
        page.get_by_label("Category", exact=True).last.fill("QA")
        page.get_by_label("Price (INR)").fill("12.34")
        page.get_by_label("Stock", exact=True).fill("4")
        page.get_by_role("button", name="Create product").click()
        expect(page.get_by_text("Product created.")).to_be_visible()
        page.get_by_label("Search").fill(sku)
        page.get_by_role("button", name="Apply").click()
        expect(page.get_by_text(sku)).to_be_visible()
        page.get_by_role("button", name="Edit", exact=True).click()
        page.get_by_label("Stock", exact=True).fill("8")
        page.get_by_role("button", name="Save changes").click()
        expect(page.get_by_text("Product updated.")).to_be_visible()
        page.get_by_role("button", name="Delete", exact=True).click()
        page.get_by_role("button", name="Delete product").click()
        expect(page.get_by_text("Product deleted.")).to_be_visible()
        expect(page.get_by_text("No matching products.")).to_be_visible()
        page.get_by_role("button", name="Clear").click()
        expect(page.get_by_text("Premium basmati rice 5 kg")).to_be_visible()
        page.set_viewport_size({"width": 390, "height": 844})
        page.screenshot(path=out / "catalog-mobile.png", full_page=True)
        print("PASS browser create, filter, edit, delete; desktop and mobile screenshots captured.")
    finally:
        # Best-effort removal of this test's unique SKU on partial failure.
        try:
            response = page.request.get(base.rstrip("/")+"/api/v1/products?q="+sku)
            if response.ok:
                for item in response.json()["items"]:
                    if item["sku"] == sku:
                        page.request.delete(base.rstrip("/")+"/api/v1/products/"+str(item["id"])+"?version="+str(item["version"]))
        finally:
            browser.close()
