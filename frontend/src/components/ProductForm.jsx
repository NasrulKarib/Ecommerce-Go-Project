import React, { useState } from 'react';
import axios from 'axios';
import { API_URLS } from '../config/api';

const initialState = {
  title: '',
  price: '',
  description: '',
  imgUrl: '',
};

function ProductForm({ onProductAdded }) {
  const [form, setForm] = useState(initialState);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  const handleChange = (e) => {
    const { name, value } = e.target;
    setForm((prev) => ({ ...prev, [name]: value }));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setLoading(true);
    setError('');
    setSuccess('');
    try {
      const res = await axios.post(API_URLS.CREATE_PRODUCT, {
        title: form.title,
        price: parseFloat(form.price),
        description: form.description,
        imgUrl: form.imgUrl || 'https://images.unsplash.com/photo-1560806887-1e4cd0b6cbd6?w=400',
      });
      onProductAdded(res.data);
      setSuccess('Product added!');
      setForm(initialState);
    } catch (err) {
      setError(err.response?.data || 'Failed to add product');
    } finally {
      setLoading(false);
    }
  };

  return (
    <form className="product-form" onSubmit={handleSubmit}>
      <label htmlFor="title">Name</label>
      <input
        id="title"
        name="title"
        type="text"
        value={form.title}
        onChange={handleChange}
        required
        placeholder="e.g. Fresh Red Apples"
      />
      <label htmlFor="price">Price</label>
      <input
        id="price"
        name="price"
        type="number"
        min="0"
        step="0.01"
        value={form.price}
        onChange={handleChange}
        required
        placeholder="e.g. 2.99"
      />
      <label htmlFor="description">Description</label>
      <textarea
        id="description"
        name="description"
        value={form.description}
        onChange={handleChange}
        required
        placeholder="e.g. Crisp and sweet red apples, perfect for snacking or baking"
      />
      <label htmlFor="imgUrl">Image URL (optional)</label>
      <input
        id="imgUrl"
        name="imgUrl"
        type="url"
        value={form.imgUrl}
        onChange={handleChange}
        placeholder="e.g. https://images.unsplash.com/..."
      />
      <button type="submit" disabled={loading}>
        {loading ? 'Adding...' : 'Add Product'}
      </button>
      {error && <div style={{ color: 'red', marginTop: 8 }}>{error}</div>}
      {success && <div style={{ color: 'green', marginTop: 8 }}>{success}</div>}
    </form>
  );
}

export default ProductForm; 