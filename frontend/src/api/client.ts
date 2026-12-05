import type { ApiEnvelope, CreateOrderInput, Order, Product, ProductListResponse, StockDirection } from "./types";

export class APIError extends Error {
    public readonly status: number;
    public readonly body: { code: string; sku?: string; available?: number };

    constructor(
        message: string,
        status: number,
        body: { code: string; sku?: string; available?: number },
    ) {
        super(message);
        this.status = status;
        this.body = body;
    }
}

async function requestEnvelope<
    T,
    TResponse extends ApiEnvelope<T> = ApiEnvelope<T>,
>(
    path: string,
    init?: RequestInit,
): Promise<TResponse> {
    const response = await fetch(path, {
        ...init,
        headers: { "Content-Type": "application/json", ...init?.headers },
    });
    const payload = (await response.json()) as TResponse;

    if (!response.ok || !payload.success) {
        throw new APIError(
            payload.error?.message ?? "Request failed",
            response.status,
            payload.error ?? { code: "UNKNOWN" },
        );
    }
    return payload;
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
    return (await requestEnvelope<T>(path, init)).data;
}

export function getProducts(
    search: string,
    page = 1,
    limit = 10,
): Promise<ProductListResponse> {
    const params = new URLSearchParams({
        search,
        page: String(page),
        limit: String(limit),
    });
    return requestEnvelope<Product[], ProductListResponse>(`/api/products?${params}`);
}

export function adjustStock(
    id: number,
    type: StockDirection,
    qty: number,
    note: string,
) {
    return request<string>(`/api/products/${id}/stock`, {
        method: "POST",
        body: JSON.stringify({ type, qty, note }),
    });
}

export function createOrder(input: CreateOrderInput) {
    return request<Order>("/api/orders", {
        method: "POST",
        body: JSON.stringify(input),
    });
}

export function getOrder(id: number) {
    return request<Order>(`/api/orders/${id}`);
}

export function cancelOrder(id: number) {
    return request<string>(`/api/orders/${id}/cancel`, { method: "POST" });
}
