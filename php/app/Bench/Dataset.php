<?php

namespace App\Bench;

use Illuminate\Support\Facades\DB;

/**
 * The seeded dataset (SPEC.md): built once into the tpl_* tables with SQL only (deterministic, no randomness), and
 * copied back into the live tables by reset(), a step at a time, so every application starts from the same data.
 */
final class Dataset
{
    public const TABLES = ['categories', 'products', 'customers', 'orders', 'order_items'];

    public const SIZES = ['categories' => 50, 'products' => 50_000, 'customers' => 200_000, 'orders' => 1_000_000];

    /** Rows copied per reset step: each step stays well under ten seconds. */
    private const STEP_ROWS = 250_000;

    private const WORDS = ['Ultra', 'Classic', 'Smart', 'Eco', 'Pro', 'Mini', 'Max', 'Fresh', 'Prime', 'Urban',
        'Royal', 'Swift', 'Bright', 'Pure', 'Nova', 'Solid', 'Lunar', 'Coral', 'Amber', 'Arctic'];

    private const NOUNS = ['Kettle', 'Lamp', 'Chair', 'Bottle', 'Backpack', 'Charger', 'Speaker', 'Mug', 'Blender',
        'Towel', 'Notebook', 'Headphones', 'Jacket', 'Sneakers', 'Watch', 'Wallet', 'Pillow', 'Toaster', 'Fan', 'Mixer'];

    private const FIRST = ['Amal', 'Nimal', 'Kasun', 'Dilini', 'Sachini', 'Ruwan', 'Tharindu', 'Ishara', 'Chamari',
        'Lahiru', 'Nadeesha', 'Pradeep', 'Sanduni', 'Heshan', 'Malsha', 'Dinuka', 'Yasodha', 'Kavindu', 'Rashmi', 'Thilina'];

    private const LAST = ['Perera', 'Fernando', 'Silva', 'Jayasinghe', 'Bandara', 'Wijesinghe', 'Gunawardena',
        'Ratnayake', 'Dissanayake', 'Herath', 'Karunaratne', 'Senanayake', 'Abeysekera', 'Weerasinghe', 'Rajapaksa',
        'Gamage', 'Liyanage', 'Kumara', 'Samarasinghe', 'Mendis'];

    private const CITIES = ['Colombo', 'Kandy', 'Galle', 'Jaffna', 'Negombo', 'Matara', 'Kurunegala', 'Anuradhapura',
        'Ratnapura', 'Badulla', 'Trincomalee', 'Batticaloa', 'Nuwara Eliya', 'Kalutara', 'Gampaha', 'Hambantota',
        'Polonnaruwa', 'Vavuniya', 'Kegalle', 'Puttalam'];

    /** The schema and the snapshot tables; safe to run on every deploy. */
    public static function install(): void
    {
        DB::unprepared(file_get_contents(database_path('bench-schema.sql')));
        foreach (self::TABLES as $table) {
            DB::statement("CREATE TABLE IF NOT EXISTS tpl_{$table} LIKE {$table}");
        }
        DB::statement('CREATE TABLE IF NOT EXISTS bench_state (k VARCHAR(32) PRIMARY KEY, v VARCHAR(255) NOT NULL) ENGINE=InnoDB');
    }

    public static function seeded(): bool
    {
        return DB::table('tpl_orders')->count() === self::SIZES['orders'];
    }

    /** The seeding steps, in order: each one stays well under ten seconds on a small server. */
    public static function seedSteps(): array
    {
        $steps = ['numbers', 'categories', 'products', 'customers'];
        for ($from = 1; $from <= self::SIZES['orders']; $from += 100_000) {
            $steps[] = "orders:{$from}";
        }
        $steps[] = 'cleanup';

        return $steps;
    }

    /**
     * Runs one seeding step into the tpl_* tables (`$restart` starts from scratch). The snapshot is complete when
     * the answer says done; then reset() copies it into the live tables.
     *
     * @return array{done: bool, progress: float, step: string}
     */
    public static function seedStep(bool $restart = false): array
    {
        if ($restart) {
            DB::table('bench_state')->where('k', 'seed')->delete();
        }
        $steps = self::seedSteps();
        $index = (int) (DB::table('bench_state')->where('k', 'seed')->value('v') ?? 0);
        if ($index >= count($steps)) {
            return ['done' => true, 'progress' => 1.0, 'step' => 'seeded'];
        }
        self::runSeedStep($steps[$index]);
        DB::table('bench_state')->updateOrInsert(['k' => 'seed'], ['v' => (string) ($index + 1)]);

        return [
            'done' => $index + 1 >= count($steps),
            'progress' => round(($index + 1) / count($steps), 4),
            'step' => 'seed '.$steps[$index],
        ];
    }

    private static function runSeedStep(string $step): void
    {
        $quote = fn (array $values) => implode(', ', array_map(fn ($v) => DB::getPdo()->quote($v), $values));
        $anchor = DB::getPdo()->quote(Bench::ANCHOR);

        if ($step === 'numbers') {
            foreach (array_reverse(self::TABLES) as $table) {
                DB::statement("TRUNCATE TABLE tpl_{$table}");
            }
            DB::statement('DROP TABLE IF EXISTS bench_seq');
            DB::statement('CREATE TABLE bench_seq (n INT UNSIGNED NOT NULL PRIMARY KEY) ENGINE=InnoDB');
            DB::statement('DROP TABLE IF EXISTS bench_digit');
            DB::statement('CREATE TABLE bench_digit (d TINYINT UNSIGNED NOT NULL) ENGINE=InnoDB');
            DB::statement('INSERT INTO bench_digit VALUES (0),(1),(2),(3),(4),(5),(6),(7),(8),(9)');
            DB::statement('INSERT INTO bench_seq (n)
                SELECT 1 + a.d + b.d * 10 + c.d * 100 + d.d * 1000 + e.d * 10000 + f.d * 100000
                FROM bench_digit a, bench_digit b, bench_digit c, bench_digit d, bench_digit e, bench_digit f');
            DB::statement('DROP TABLE bench_digit');
        } elseif ($step === 'categories') {
            DB::statement('INSERT INTO tpl_categories (id, name)
                SELECT n, CONCAT(ELT(1 + (n - 1) % 20, '.$quote(self::NOUNS).'), "s ", LPAD(n, 2, "0"))
                FROM bench_seq WHERE n <= ?', [self::SIZES['categories']]);
        } elseif ($step === 'products') {
            DB::statement('INSERT INTO tpl_products (id, category_id, sku, name, price_cents, stock, created_at)
                SELECT n, 1 + n % 50, CONCAT("SKU-", LPAD(n, 6, "0")),
                    CONCAT(ELT(1 + (n * 7) % 20, '.$quote(self::WORDS).'), " ", ELT(1 + (n * 13) % 20, '.$quote(self::NOUNS).'), " ", n),
                    199 + (n * 7919) % 99800, 100 + n % 400, '.$anchor.' - INTERVAL n MINUTE
                FROM bench_seq WHERE n <= ?', [self::SIZES['products']]);
        } elseif ($step === 'customers') {
            DB::statement('INSERT INTO tpl_customers (id, name, email, city, created_at)
                SELECT n, CONCAT(ELT(1 + (n * 3) % 20, '.$quote(self::FIRST).'), " ", ELT(1 + (n * 11) % 20, '.$quote(self::LAST).')),
                    CONCAT("customer", n, "@example.com"), ELT(1 + (n * 17) % 20, '.$quote(self::CITIES).'),
                    '.$anchor.' - INTERVAL (n * 2) MINUTE
                FROM bench_seq WHERE n <= ?', [self::SIZES['customers']]);
        } elseif (str_starts_with($step, 'orders:')) {
            // Items first (1–7 per order, about 4 on average), then the orders with their totals from the items.
            $from = (int) substr($step, 7);
            $to = $from + 99_999;
            DB::statement('INSERT INTO tpl_order_items (order_id, product_id, quantity, unit_price_cents)
                SELECT o.n, 1 + (o.n * 7 + j.n * 7919) % 50000, 1 + (o.n + j.n) % 5, p.price_cents
                FROM bench_seq o
                JOIN bench_seq j ON j.n <= 1 + (o.n * 31) % 7
                JOIN tpl_products p ON p.id = 1 + (o.n * 7 + j.n * 7919) % 50000
                WHERE o.n BETWEEN ? AND ?
                ORDER BY o.n, j.n', [$from, $to]);
            DB::statement('INSERT INTO tpl_orders (id, customer_id, status, total_cents, created_at)
                SELECT i.order_id, 1 + (i.order_id * 7919) % 200000,
                    ELT(1 + i.order_id % 10, "paid", "paid", "paid", "paid", "paid", "paid", "paid", "refunded", "pending", "cancelled"),
                    SUM(i.quantity * i.unit_price_cents),
                    '.$anchor.' - INTERVAL ((i.order_id * 104729) % 63072000) SECOND
                FROM tpl_order_items i WHERE i.order_id BETWEEN ? AND ?
                GROUP BY i.order_id', [$from, $to]);
        } elseif ($step === 'cleanup') {
            DB::statement('DROP TABLE IF EXISTS bench_seq');
        }
    }

    /**
     * One reset step: copies up to STEP_ROWS rows of the snapshot into the live tables. The first step empties the
     * live tables (as does `$restart`, which abandons a reset left half-way); the last one analyzes them.
     *
     * @return array{done: bool, progress: float, step: string}
     */
    public static function resetStep(bool $restart = false): array
    {
        if ($restart) {
            DB::table('bench_state')->where('k', 'reset')->delete();
        }
        $state = DB::table('bench_state')->where('k', 'reset')->value('v');
        if ($state === null) {
            foreach (self::TABLES as $table) {
                DB::statement("TRUNCATE TABLE {$table}");
            }
            $state = '0:0';
        }
        [$index, $after] = array_map('intval', explode(':', $state));
        $totals = self::snapshotCounts();
        $grand = array_sum($totals);

        if ($index >= count(self::TABLES)) {
            foreach (self::TABLES as $table) {
                DB::statement("ANALYZE TABLE {$table}");
            }
            DB::table('bench_state')->where('k', 'reset')->delete();

            return ['done' => true, 'progress' => 1.0, 'step' => 'analyzed'];
        }

        $table = self::TABLES[$index];
        $last = (int) DB::table("tpl_{$table}")->where('id', '>', $after)->orderBy('id')->offset(self::STEP_ROWS - 1)->value('id');
        $upTo = $last > 0 ? $last : PHP_INT_MAX;
        DB::statement("INSERT INTO {$table} SELECT * FROM tpl_{$table} WHERE id > ? AND id <= ?", [$after, $upTo]);
        $copied = (int) DB::table("tpl_{$table}")->where('id', '<=', min($upTo, PHP_INT_MAX))->count();
        $next = $last > 0 ? "{$index}:{$last}" : ($index + 1).':0';
        DB::table('bench_state')->updateOrInsert(['k' => 'reset'], ['v' => $next]);

        $done = array_sum(array_slice($totals, 0, $index)) + min($copied, $totals[$table]);

        return [
            'done' => false,
            'progress' => round($grand > 0 ? $done / $grand : 0, 4),
            'step' => "{$table} ".min($copied, $totals[$table]).'/'.$totals[$table],
        ];
    }

    /** @return array<string, int> */
    public static function counts(string $prefix = ''): array
    {
        $out = [];
        foreach (self::TABLES as $table) {
            $out[$table] = DB::table($prefix.$table)->count();
        }

        return $out;
    }

    /** @return array<string, int> */
    private static function snapshotCounts(): array
    {
        return cache()->store('array')->rememberForever('bench.snapshot', fn () => self::counts('tpl_'));
    }
}
