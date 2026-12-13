<?php

namespace App\Http\Controllers;

use App\Bench\Bench;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class ApiController extends Controller
{
    public function customer(int $id): JsonResponse
    {
        $customer = DB::table('customers')->where('id', $id)->first(['id', 'name', 'email', 'city']);
        if ($customer === null) {
            return response()->json(['message' => 'Not found.'], 404);
        }
        $stats = DB::table('orders')->where('customer_id', $id)
            ->selectRaw('COUNT(*) AS orders_count, COALESCE(SUM(total_cents), 0) AS lifetime_cents')
            ->first();

        return response()->json([
            'id' => (int) $customer->id,
            'name' => $customer->name,
            'email' => $customer->email,
            'city' => $customer->city,
            'orders_count' => (int) $stats->orders_count,
            'lifetime_cents' => (int) $stats->lifetime_cents,
        ]);
    }

    public function storeOrder(Request $request): JsonResponse
    {
        $customerId = $request->input('customer_id');
        $items = $request->input('items');
        if (! is_int($customerId) || $customerId < 1 || ! is_array($items) || ! array_is_list($items) || count($items) < 1 || count($items) > 10) {
            return response()->json(['message' => 'customer_id and 1 to 10 items are required.'], 422);
        }
        foreach ($items as $item) {
            if (! is_array($item) || ! is_int($item['product_id'] ?? null) || ! is_int($item['quantity'] ?? null)
                || $item['product_id'] < 1 || $item['quantity'] < 1 || $item['quantity'] > 20) {
                return response()->json(['message' => 'Each item needs a product_id and a quantity of 1 to 20.'], 422);
            }
        }

        return DB::transaction(function () use ($customerId, $items): JsonResponse {
            if (! DB::table('customers')->where('id', $customerId)->exists()) {
                return response()->json(['message' => 'Unknown customer.'], 422);
            }
            $prices = DB::table('products')->whereIn('id', array_column($items, 'product_id'))->pluck('price_cents', 'id');
            $total = 0;
            foreach ($items as $item) {
                if (! isset($prices[$item['product_id']])) {
                    return response()->json(['message' => 'Unknown product.'], 422);
                }
                $total += (int) $prices[$item['product_id']] * $item['quantity'];
            }
            $orderId = DB::table('orders')->insertGetId([
                'customer_id' => $customerId,
                'status' => 'paid',
                'total_cents' => $total,
                'created_at' => Bench::ANCHOR,
            ]);
            DB::table('order_items')->insert(array_map(fn ($item) => [
                'order_id' => $orderId,
                'product_id' => $item['product_id'],
                'quantity' => $item['quantity'],
                'unit_price_cents' => (int) $prices[$item['product_id']],
            ], $items));
            foreach ($items as $item) {
                DB::table('products')->where('id', $item['product_id'])->decrement('stock', $item['quantity']);
            }

            return response()->json(['id' => (int) $orderId, 'total_cents' => $total], 201);
        });
    }
}
