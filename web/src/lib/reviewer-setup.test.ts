import { describe, expect, it } from "vitest";
import { reviewerCommand } from "./reviewer-setup";

describe("reviewerCommand", () => {
  it("knows containers and pods, and nothing that a shell could read differently", () => {
    expect(reviewerCommand("4c910fa7e020", "sign-in")).toBe("sudo docker exec -it 4c910fa7e020 openlog-reviewer sign-in");
    expect(reviewerCommand("openlog-reviewer-7d9c5b6f4-x2x9k", "status")).toBe("kubectl exec -it openlog-reviewer-7d9c5b6f4-x2x9k -- openlog-reviewer status");
    for (const bad of ["$(id)", "4c910fa7e020; rm -rf /", "my reviewer", "", "4C910FA7E020"]) expect(reviewerCommand(bad, "sign-in")).toBeNull();
  });
});
