import React, { useState, useEffect } from 'react';
import ProductForm from './components/ProductForm';
import ProductList from './components/ProductList';
import { API_URLS } from './config/api';
import './App.css';

function App() {
  const [products, setProducts] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  // Fetch products from backend
  const fetchProducts = async () => {
    setLoading(true);
    setError('');
    try {
      const res = await fetch(API_URLS.PRODUCTS);
      if (!res.ok) throw new Error('Failed to fetch products');
      const data = await res.json();
      setProducts(data);
    } catch (err) {
      setError(err.message || 'Error fetching products');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchProducts();
  }, []);

  // Add new product to list after creation
  const handleProductAdded = (product) => {
    setProducts((prev) => [...prev, product]);
  };

  return (
    <div className="app-container">
      <h1>Fruit Shop</h1>
      <ProductForm onProductAdded={handleProductAdded} />
      <hr />
      <ProductList products={products} loading={loading} error={error} onReload={fetchProducts} />
    </div>
  );
}

export default App;
