import { formatPercent } from "./format";

/** The share of messages that passed, rounded down: 9,999 of 10,000 is not all of them. */
export const passShare = (passed: number, messages: number) => (messages > 0 ? formatPercent(Math.floor((passed / messages) * 1000) / 1000, undefined, 1) : "–");
