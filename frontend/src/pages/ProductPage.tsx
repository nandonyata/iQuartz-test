import { useEffect, useState } from "react";
import type { Product } from "../api/types";
import { getProducts } from "../api/client";
import { toast } from "react-toastify";

export function ProductPage() {
    const [products, setProducts] = useState<Product[]>([]);
    // const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        async function loadProducts() {
            try {
                const response = await getProducts("");
                setProducts(response.data);
            } catch {
                toast.error("Error fetching products")
            }
        }

        void loadProducts();
    }, []);

    return (
        <div>
            <h1>Products</h1>

            <table border={1} cellPadding={10}>
                <thead>
                    <tr>
                        <th>SKU</th>
                        <th>Name</th>
                        <th>Price</th>
                        <th>Stock Status</th>
                        <th>Last Movement</th>
                        <th>Action</th>
                    </tr>
                </thead>
                <tbody>
                    {/*<tr>
                        <td>SKU-1001</td>
                        <td>Wireless Mouse</td>
                        <td>Rp 150,000</td>
                        <td>In Stock (120)</td>
                        <td>2026-12-03 - Stock in (+50)</td>
                    </tr>*/}
                    {products.map((p) => (
                        <tr key={p.ID}>
                            <td>{p.sku}</td>
                            <td>{p.name}</td>
                            <td>Rp {p.price}</td>
                            <td>Stock ({p.stock})</td>
                            <td>-</td>
                            <td><button type="button">Detail</button></td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}
