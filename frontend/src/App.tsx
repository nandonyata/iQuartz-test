import { ToastContainer } from "react-toastify";
import { ProductPage } from "./pages/ProductPage";
import { BrowserRouter, Routes, Route } from "react-router-dom";
import { OrderPage } from "./pages/OrderPage";
import { OrderDetailPage } from "./pages/OrderDetailPage";

function App() {
    return (
        <BrowserRouter>
            <ToastContainer position="top-right" autoClose={3000} />

            <Routes>
                <Route path="/" element={<ProductPage />}></Route>
                <Route path="/orders/new" element={<OrderPage />}></Route>
                <Route path="/orders/:id" element={<OrderDetailPage />}></Route>
            </Routes>
        </BrowserRouter>
    );
}

export default App;
