export type Product = {
  ID: number; // Current Go backend uses GORM's uppercase JSON field.
  sku: string;
  name: string;
  price: number;
  stock: number;
  is_active: boolean;
  last_movement_at: string | null;
};

export type StockDirection = "in" | "out";

export type OrderItem = {
  sku: string;
  qty: number;
  unit_price: number;
};

export type Order = {
  ID: number;
  customer: string;
  status: "CREATED" | "CANCELLED";
  total: number;
  cancelled_at: string | null;
  items: OrderItem[];
};

export type ApiErrorBody = {
  code: string;
  message: string;
  sku?: string;
  available?: number;
};

export type ApiEnvelope<T> = {
  success: boolean;
  data: T;
  error: ApiErrorBody | null;
};

export type ProductListResponse = ApiEnvelope<Product[]> & {
  page: number;
  limit: number;
  total: number;
};

export type CreateOrderInput = {
  customer: string;
  items: Array<{ sku: string; qty: number }>;
};
