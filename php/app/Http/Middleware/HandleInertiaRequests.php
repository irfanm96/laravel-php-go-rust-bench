<?php

namespace App\Http\Middleware;

use Illuminate\Http\Request;
use Inertia\Middleware;

class HandleInertiaRequests extends Middleware
{
    protected $rootView = 'app';

    /** @return array<string, mixed> */
    public function share(Request $request): array
    {
        return [
            'app' => ['name' => 'php', 'framework' => 'Laravel '.app()->version().' (PHP '.PHP_MAJOR_VERSION.'.'.PHP_MINOR_VERSION.')'],
        ];
    }
}
