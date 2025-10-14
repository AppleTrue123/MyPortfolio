'use client'

import React from 'react';
import Link from 'next/link';

export const Footer: React.FC = () => {
  return (
    <footer className="border-t border-gray-200 bg-gray-50">
      <div className="container mx-auto px-4 py-12">
        <div className="grid grid-cols-1 md:grid-cols-4 gap-8">
          {/* Brand */}
          <div className="space-y-4">
            <div className="flex items-center space-x-2">
              <div className="h-8 w-8 rounded-lg bg-primary-600" />
              <span className="text-xl font-bold">MyPortfolio</span>
            </div>
            <p className="text-gray-600 text-sm">
              一个展示个人项目和技能的作品集网站
            </p>
          </div>

          {/* Quick Links */}
          <div className="space-y-4">
            <h3 className="font-semibold">快速链接</h3>
            <ul className="space-y-2 text-sm">
              <li>
                <Link href="/" className="text-gray-600 hover:text-gray-900">
                  首页
                </Link>
              </li>
              <li>
                <Link href="/projects" className="text-gray-600 hover:text-gray-900">
                  项目
                </Link>
              </li>
              <li>
                <Link href="/about" className="text-gray-600 hover:text-gray-900">
                  关于我
                </Link>
              </li>
              <li>
                <Link href="/contact" className="text-gray-600 hover:text-gray-900">
                  联系
                </Link>
              </li>
            </ul>
          </div>

          {/* Projects */}
          <div className="space-y-4">
            <h3 className="font-semibold">项目分类</h3>
            <ul className="space-y-2 text-sm">
              <li>
                <Link href="/projects?category=web" className="text-gray-600 hover:text-gray-900">
                  Web应用
                </Link>
              </li>
              <li>
                <Link href="/projects?category=mobile" className="text-gray-600 hover:text-gray-900">
                  移动应用
                </Link>
              </li>
              <li>
                <Link href="/projects?category=backend" className="text-gray-600 hover:text-gray-900">
                  后端服务
                </Link>
              </li>
              <li>
                <Link href="/projects?category=ai" className="text-gray-600 hover:text-gray-900">
                  AI/ML
                </Link>
              </li>
            </ul>
          </div>

          {/* Contact */}
          <div className="space-y-4">
            <h3 className="font-semibold">联系方式</h3>
            <div className="space-y-2 text-sm">
              <p className="text-gray-600">your.email@example.com</p>
              <div className="flex space-x-4">
                <a 
                  href="https://github.com" 
                  className="text-gray-600 hover:text-gray-900"
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  GitHub
                </a>
                <a 
                  href="https://linkedin.com" 
                  className="text-gray-600 hover:text-gray-900"
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  LinkedIn
                </a>
              </div>
            </div>
          </div>
        </div>

        <div className="mt-8 pt-8 border-t border-gray-200">
          <div className="flex flex-col md:flex-row justify-between items-center">
            <p className="text-sm text-gray-600">
              © 2024 MyPortfolio. All rights reserved.
            </p>
            <p className="text-sm text-gray-600 mt-2 md:mt-0">
              Built with Next.js, TypeScript & Go
            </p>
          </div>
        </div>
      </div>
    </footer>
  );
};
