import { useEffect, useState, type FormEvent } from "react";
import { APIError, createOrder, getProducts } from "../api/client";
import type { Order, Product } from "../api/types";
import { formatRupiah } from "../utils/format";
import { toast } from "react-toastify";
import { Link } from "react-router-dom";

export function OrderPage() {
    const [customer, setCustomer] = useState("");
    const [items, setItems] = useState([{ sku: "", qty: "1" }]);
    const [products, setProducts] = useState<Product[]>([]);
    const [error, setError] = useState<string | null>(null);
    const [failedSKU, setFailedSKU] = useState<string | null>(null);
    const [available, setAvailable] = useState<number | null>(null);
    const [saving, setSaving] = useState(false);
    const [createdOrder, setCreatedOrder] = useState<Order | null>(null);

    useEffect(() => {
        async function loadProducts() {
            const response = await getProducts("", 1, 1000);
            setProducts(response.data);
        }

        void loadProducts();
    }, []);

    async function handleSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();

        setError(null);
        setFailedSKU(null);
        setAvailable(null);
        setCreatedOrder(null);

        if (customer.trim() === "") {
            setError("Customer name is required.");
            toast.error("Customer name is required.");
            return;
        }

        const orderItems = items.map((item) => ({
            sku: item.sku,
            qty: Number(item.qty),
        }));

        if (orderItems.some((item) => item.sku === "" || !Number.isInteger(item.qty) || item.qty <= 0)) {
            setError("Every item needs a SKU and an integer quantity greater than 0.");
            toast.error("Every item needs a SKU and an integer quantity greater than 0.");
            return;
        }

        const skus = orderItems.map((item) => item.sku);
        if (new Set(skus).size !== skus.length) {
            setError("Each SKU can appear only once.");
            toast.error("Each SKU can appear only once.");
            return;
        }

        setSaving(true);
        try {
            const order = await createOrder({
                customer: customer.trim(),
                items: orderItems,
            });
            setCreatedOrder(order);
        } catch (caught) {
            if (caught instanceof APIError && caught.status === 409) {
                setError("Insufficient stock.");
                setFailedSKU(caught.body.sku ?? null);
                setAvailable(caught.body.available ?? null);
                toast.error("Insufficient stock.");
            } else {
                const message = caught instanceof Error ? caught.message : "Could not create order.";
                setError(message);
                toast.error(message);
            }
        } finally {
            setSaving(false);
        }
    }

    function addItem() {
        setItems([...items, { sku: "", qty: "1" }]);
    }

    function updateItem(index: number, field: "sku" | "qty", value: string) {
        setItems(
            items.map((item, itemIndex) =>
                itemIndex === index ? { ...item, [field]: value } : item,
            ),
        );
    }

    function removeItem(index: number) {
        setItems(items.filter((_, itemIndex) => itemIndex !== index));
    }

    return (
        <div>
            <h1>Create Order</h1>

            {error !== null && <p>{error}</p>}

            {createdOrder !== null && (
                <div>
                    <p>
                        Order #{createdOrder.ID} created. Server total: {formatRupiah(createdOrder.total)}
                    </p>
                    <Link to={`/orders/${createdOrder.ID}`}>View order</Link>
                </div>
            )}

            <form onSubmit={handleSubmit}>
                <label>
                    Customer name
                    <input
                        value={customer}
                        onChange={(event) => setCustomer(event.target.value)}
                    />
                </label>

                <br />
                <br />
                <h2>Items</h2>

                {items.map((item, index) => (
                    <div key={index}>
                        <label>
                            SKU
                            <select
                                value={item.sku}
                                onChange={(event) =>
                                    updateItem(index, "sku", event.target.value)
                                }
                            >
                                <option value="">Choose product</option>
                                {products.map((product) => (
                                    <option key={product.sku} value={product.sku}>
                                        {product.sku} - {product.name}
                                    </option>
                                ))}
                            </select>
                        </label>

                        {failedSKU === item.sku && (
                            <p>Only {available ?? 0} units are available.</p>
                        )}

                        <br />

                        <label>
                            Quantity
                            <input
                                type="number"
                                min="1"
                                value={item.qty}
                                onChange={(event) =>
                                    updateItem(index, "qty", event.target.value)
                                }
                            />
                        </label>

                        {items.length > 1 && (
                            <button
                                type="button"
                                onClick={() => removeItem(index)}
                            >
                                Remove item
                            </button>
                        )}

                        <br />
                        <br />
                    </div>
                ))}

                <br />
                <br />
                <button type="button" onClick={addItem}>
                  Add item
                </button>

                <br />
                <br />
                <button type="submit" disabled={saving}>
                    {saving ? "Creating..." : "Create Order"}
                </button>
            </form>
        </div>
    );
}
