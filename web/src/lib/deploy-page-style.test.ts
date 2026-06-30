import { describe, expect, it } from "vitest";
import deployPage from "../routes/deploy/+page.svelte?raw";

describe("deploy page styling regression", () => {
  it("uses the layout class hooks required by the styled deploy page", () => {
    expect(deployPage).toContain('class="deploy-page"');
    expect(deployPage).toContain('class="deploy-grid"');
    expect(deployPage).toContain('class="deploy-card"');
    expect(deployPage).toContain("<PrimaryNav />");
  });

  it("keeps deploy page copy free of mojibake placeholders", () => {
    expect(deployPage).toContain("<title>Model deploy | exo</title>");
    expect(deployPage).not.toContain("鈥?");
    expect(deployPage).not.toContain("鉁?");
    expect(deployPage).not.toContain("鈭?");
  });
});
