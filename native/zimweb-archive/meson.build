project('zimweb-archive', 'cpp', version: '0.1.0',
  default_options: ['cpp_std=c++17', 'warning_level=3', 'werror=true'])
zim_dep = dependency('libzim', version: '=9.5.0', static: true)
executable('zimweb-archive', 'main.cpp',
  dependencies: zim_dep, link_args: ['-static'], install: true)
