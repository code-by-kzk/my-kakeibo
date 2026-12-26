
import { apiGet } from "./client";

import type { Person } from "../types/expense";

export type BalanceResponse = {
    month: string;
    startMonth: string;
    amount: number;
    fromPerson: Person | null;
    toPerson: Person | null;
};

export async function fetchBalance(
    month: string,
    signal?: AbortSignal,
): Promise<BalanceResponse> {
    return apiGet<BalanceResponse>(
        `/balance?month=${encodeURIComponent(month)}`,
        signal,
    );
}
