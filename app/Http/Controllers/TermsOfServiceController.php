<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Illuminate\Routing\Controller;
use Laravel\Jetstream\Jetstream;
use League\CommonMark\Environment\Environment;
use League\CommonMark\Extension\CommonMark\CommonMarkCoreExtension;
use League\CommonMark\Extension\HeadingPermalink\HeadingPermalinkExtension;
use League\CommonMark\MarkdownConverter;

class TermsOfServiceController extends Controller
{
    /**
     * Show the terms of service for the application.
     */
    public function show(Request $request)
    {
        $environment = new Environment([
            'heading_permalink' => [
                'html_class' => 'pytho-heading-permalink',
                'id_prefix' => '',
                'fragment_prefix' => '',
                'insert' => 'before',
                'title' => '',
                'symbol' => '#',
            ],
        ]);
        $environment->addExtension(new CommonMarkCoreExtension());
        $environment->addExtension(new HeadingPermalinkExtension());

        $termsFile = Jetstream::localizedMarkdownPath('terms.md');

        return inertia('TermsOfService', [
            'terms' => (new MarkdownConverter($environment))->convert(file_get_contents($termsFile))->getContent(),
        ]);
    }
}
