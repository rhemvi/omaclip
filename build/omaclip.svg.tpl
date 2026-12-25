<svg xmlns="http://www.w3.org/2000/svg" width="512" height="512" viewBox="0 0 512 512">
  <title>Omaclip</title>
  <desc>A clipboard with a raised V key for paste.</desc>
  <defs>
    <linearGradient id="board" x2="1" y2="1">
      <stop stop-color="{{ icon_main }}"/>
      <stop offset="1" stop-color="{{ icon_main_end }}"/>
    </linearGradient>
  </defs>
  <rect x="52" y="72" width="350" height="390" rx="40" fill="{{ icon_shadow }}"/>
  <rect x="52" y="62" width="350" height="390" rx="40" fill="url(#board)"/>
  <rect x="88" y="106" width="278" height="310" rx="16" fill="{{ icon_paper }}"/>
  <path d="M134 190H320M134 240H272M134 290H204" fill="none" stroke="{{ icon_ink }}" stroke-width="22" stroke-linecap="round"/>
  <path d="M147 128Q128 128 128 109V82Q128 62 148 62H174A55 55 0 0 1 280 62H306Q326 62 326 82V109Q326 128 307 128Z" fill="{{ icon_body }}" stroke="{{ icon_edge }}" stroke-width="5"/>
  <rect x="187" y="68" width="80" height="22" rx="11" fill="{{ icon_mark }}"/>
  <rect x="244" y="284" width="224" height="206" rx="42" fill="{{ icon_shadow }}"/>
  <rect x="244" y="264" width="224" height="206" rx="42" fill="{{ icon_mark }}"/>
  <rect x="244" y="264" width="224" height="206" rx="42" fill="{{ icon_shadow }}" opacity=".32"/>
  <rect x="244" y="264" width="224" height="182" rx="42" fill="{{ icon_mark }}"/>
  <path d="M309 310L348 402H364L403 310" fill="none" stroke="{{ icon_body }}" stroke-width="32" stroke-linecap="round" stroke-linejoin="round"/>
</svg>
