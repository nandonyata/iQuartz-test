import { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { APIError, cancelOrder, getOrder } from "../api/client";
import type { Order } from "../api/types";
import { formatRupiah } from "../utils/format";
import { toast } from "react-toastify";

export function OrderDetailPage() {
    const { id } = useParams();
    const navigate = useNavigate();
    const [order, setOrder] = useState<Order | null>(null);
    const [error, setError] = useState<string | null>(null);
    const [loading, setLoading] = useState(true);
    const [cancelling, setCancelling] = useState(false);

    useEffect(() => {
        async function loadOrder() {
            try {
                const response = await getOrder(Number(id));
                setOrder(response);
            } catch (caught) {
                const message = caught instanceof Error ? caught.message : "Could not load order.";
                setError(message);
                toast.error(message);
            } finally {
                setLoading(false);
            }
        }

        void loadOrder();
    }, [id]);

    async function handleCancel() {
        if (order === null) return;

        const confirmed = window.confirm("Cancel this order and restore stock?");
        if (!confirmed) return;

        setCancelling(true);
        setError(null);

        try {
            await cancelOrder(order.ID);
            toast.success("Order cancelled. Stock restored.");
            navigate("/");
        } catch (caught) {
            if (caught instanceof APIError && caught.status === 409) {
                setError("This order is already cancelled.");
                toast.error("This order is already cancelled.");
            } else {
                const message = caught instanceof Error ? caught.message : "Could not cancel order.";
                setError(message);
                toast.error(message);
            }
        } finally {
            setCancelling(false);
        }
    }

    if (loading) {
        return <p>Loading order...</p>;
    }

    if (error !== null) {
        return (
            <div>
                <p>{error}</p>
                <Link to="/">Back to products</Link>
            </div>
        );
    }

    if (order === null) {
        return null;
    }

    return (
        <div>
            <p><Link to="/">Back to products</Link></p>
            <h1>Order #{order.ID}</h1>
            <p>Customer: {order.customer}</p>
            <p>Status: {order.status}</p>

            <table border={1} cellPadding={10}>
                <thead>
                    <tr>
                        <th>SKU</th>
                        <th>Quantity</th>
                        <th>Unit price</th>
                    </tr>
                </thead>
                <tbody>
                    {order.items.map((item) => (
                        <tr key={item.sku}>
                            <td>{item.sku}</td>
                            <td>{item.qty}</td>
                            <td>{formatRupiah(item.unit_price)}</td>
                        </tr>
                    ))}
                </tbody>
            </table>

            <h2>Total: {formatRupiah(order.total)}</h2>

            {order.status === "CREATED" && (
                <button type="button" disabled={cancelling} onClick={handleCancel}>
                    {cancelling ? "Cancelling..." : "Cancel Order"}
                </button>
            )}
        </div>
    );
}
