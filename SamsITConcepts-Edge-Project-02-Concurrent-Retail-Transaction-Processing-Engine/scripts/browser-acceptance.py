#!/usr/bin/env python3
"""Optional browser acceptance. Install playwright separately; see validation report."""
import os
from playwright.sync_api import sync_playwright, expect
base=os.getenv("BASE_URL","http://127.0.0.1:3001")
with sync_playwright() as p:
 options={"headless":True,"timeout":15000}
 if os.getenv("CHROMIUM_BIN"):options["executable_path"]=os.environ["CHROMIUM_BIN"]
 browser=p.chromium.launch(**options)
 try:
  page=browser.new_page(viewport={"width":1440,"height":900})
  page.goto(base,wait_until="domcontentloaded",timeout=15000)
  expect(page.get_by_role("heading",name="Transaction processing engine")).to_be_visible()
  expect(page.get_by_role("button",name="Submit 8 transaction(s)")).to_be_enabled()
  page.get_by_label("Product",exact=True).select_option("QA-LOAD")
  page.get_by_label("Batch size").fill("3")
  prefix=page.get_by_label("Request key prefix").input_value()
  page.get_by_role("button",name="Submit 3 transaction(s)").click()
  expect(page.get_by_text("3 durable transaction(s) accepted or replayed.",exact=False)).to_be_visible()
  row=page.get_by_role("row").filter(has_text=prefix+"-001")
  expect(row).to_contain_text("completed",timeout=15000)
  page.get_by_role("button",name="Submit 3 transaction(s)").click()
  expect(page.get_by_text("3 durable transaction(s) accepted or replayed.",exact=False)).to_be_visible()
  page.get_by_label("Status",exact=True).select_option("completed")
  expect(row).to_be_visible()
  page.set_viewport_size({"width":390,"height":844})
  expect(page.get_by_role("heading",name="Transaction processing engine")).to_be_visible()
  print("PASS browser submit, terminal status, replay and filter")
 finally:browser.close()
