const { MongoClient } = require('mongodb');

const uri = 'mongodb://localhost:27017';
const dbName = 'ecommerce_db';

const products = [
    {
        name: 'Wireless Headphones',
        description: 'Premium noise-cancelling wireless headphones with 30-hour battery life',
        category: 'Electronics',
        price: 199.99,
        stock: 50,
        rating: 4.5,
        created_at: new Date()
    },
    {
        name: 'Smart Watch',
        description: 'Fitness tracking smartwatch with heart rate monitor',
        category: 'Electronics',
        price: 299.99,
        stock: 30,
        rating: 4.3,
        created_at: new Date()
    },
    {
        name: 'Running Shoes',
        description: 'Lightweight running shoes with advanced cushioning',
        category: 'Sports',
        price: 89.99,
        stock: 100,
        rating: 4.7,
        created_at: new Date()
    },
    {
        name: 'Yoga Mat',
        description: 'Non-slip eco-friendly yoga mat',
        category: 'Sports',
        price: 29.99,
        stock: 200,
        rating: 4.6,
        created_at: new Date()
    },
    {
        name: 'Programming Book',
        description: 'Complete guide to modern web development',
        category: 'Books',
        price: 49.99,
        stock: 75,
        rating: 4.8,
        created_at: new Date()
    },
    {
        name: 'Coffee Maker',
        description: 'Automatic programmable coffee maker',
        category: 'Home',
        price: 79.99,
        stock: 40,
        rating: 4.4,
        created_at: new Date()
    },
    {
        name: 'Skincare Set',
        description: 'Complete skincare routine set',
        category: 'Beauty',
        price: 69.99,
        stock: 60,
        rating: 4.5,
        created_at: new Date()
    },
    {
        name: 'Designer T-Shirt',
        description: 'Premium cotton designer t-shirt',
        category: 'Clothing',
        price: 39.99,
        stock: 150,
        rating: 4.2,
        created_at: new Date()
    },
    {
        name: 'Laptop Stand',
        description: 'Ergonomic adjustable laptop stand',
        category: 'Electronics',
        price: 45.99,
        stock: 80,
        rating: 4.6,
        created_at: new Date()
    },
    {
        name: 'Water Bottle',
        description: 'Insulated stainless steel water bottle',
        category: 'Sports',
        price: 24.99,
        stock: 150,
        rating: 4.7,
        created_at: new Date()
    }
];

async function seedDatabase() {
    const client = new MongoClient(uri);

    try {
        await client.connect();
        console.log('✅ Connected to MongoDB');

        const db = client.db(dbName);

        // Clear existing products
        await db.collection('products').deleteMany({});
        console.log('🗑️  Cleared existing products');

        // Insert new products
        const result = await db.collection('products').insertMany(products);
        console.log(`✅ Inserted ${result.insertedCount} products`);

        console.log('\n📦 Sample Products:');
        products.forEach((p, i) => console.log(`  ${i + 1}. ${p.name} - ${p.price}`));

    } catch (error) {
        console.error('❌ Error:', error);
    } finally {
        await client.close();
        console.log('\n✅ Database seeding complete!');
    }
}

seedDatabase();