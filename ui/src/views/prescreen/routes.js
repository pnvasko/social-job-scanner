let generalAcl = ['user']
let general403 = 'Error403'

// Page-only routes. The DefaultLayouts wrapper is applied once by the top-level
// router config (src/router/routes.js) so it stays mounted while navigating
// between sibling pages instead of being torn down and remounted each time.
const moduleRoutes = [
  {
    path: 'prescreen',
    name: 'Prescreen',
    component: () => import('./Index'),
    meta: { availableui: generalAcl, forbiddenRedirect: general403 },
  },
]

export default moduleRoutes
