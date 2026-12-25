// The icons we use, under our own names. The rest of the app imports only from here, so a drawing can change in one
// place. The files next to this one are Hairline Icons (MIT): https://hairlineui.com/icons
import type { ComponentType } from 'react';

import type { IconProps } from './icon-base';

export type Icon = ComponentType<IconProps>;

export { ActivityIcon } from './activity';
export { ArrowLeftIcon } from './arrow-left';
export { BanIcon as ForbiddenIcon } from './ban';
export { BranchIcon as GitBranchIcon } from './branch';
export { BriefcaseIcon } from './briefcase';
export { CameraIcon } from './camera';
export { CheckIcon } from './check';
export { ChevronRightIcon } from './chevron-right';
export { CircleIcon } from './circle';
export { CircleCheckIcon as CheckCircleIcon } from './circle-check';
export { CircleMinusIcon as MinusCircleIcon } from './circle-minus';
export { CircleXIcon as XCircleIcon } from './circle-x';
export { ClipboardListIcon as ClipboardIcon } from './clipboard-list';
export { ClockIcon } from './clock';
export { CopyIcon } from './copy';
export { CreditCardIcon } from './credit-card';
export { CrownIcon } from './crown';
export { EyeIcon } from './eye';
export { EyeClosedIcon } from './eye-closed';
export { GlobeIcon } from './globe';
export { GridIcon } from './grid';
export { HistoryIcon } from './history';
export { HomeIcon } from './home';
export { KeyIcon } from './key';
export { LayersIcon } from './layers';
export { LogOutIcon as SignOutIcon } from './log-out';
export { MailIcon } from './mail';
export { MapPinIcon } from './map-pin';
export { MaximizeIcon } from './maximize';
export { MessageCircleIcon as ChatIcon } from './message-circle';
export { MoreIcon } from './more';
export { PhoneIcon } from './phone';
export { PieChartIcon as ChartPieIcon } from './pie-chart';
export { PlugIcon } from './plug';
export { PlusIcon } from './plus';
export { SearchIcon } from './search';
export { SendIcon } from './send';
export { SettingsIcon } from './settings';
export { ShieldIcon } from './shield';
export { ShieldCheckIcon } from './shield-check';
export { ShoppingCartIcon } from './shopping-cart';
export { UserIcon } from './user';
export { UserMinusIcon } from './user-minus';
export { UserPlusIcon } from './user-plus';
export { UsersIcon } from './users';
export { WarningIcon } from './warning';
export { XIcon } from './x';
