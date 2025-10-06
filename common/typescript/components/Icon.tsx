/** @jsx jsx */
import { jsx } from '@emotion/react';
import React from 'react';
import * as IconComponents from 'react-feather';
import { CSSInterpolation } from '@emotion/serialize';
import HorizontalArrowsIcon from './icons/HorizontalArrows';
import VerticalArrowsIcon from './icons/VerticalArrows';

// TODO: is this type necessary? If its not, remove it.
// reference: https://feathericons.com/
type Icon =
  | 'activity'
  | 'airplay'
  | 'alert-circle'
  | 'alert-octagon'
  | 'alert-triangle'
  | 'align-center'
  | 'align-justify'
  | 'align-left'
  | 'align-right'
  | 'anchor'
  | 'aperture'
  | 'archive'
  | 'arrow-down-circle'
  | 'arrow-down-left'
  | 'arrow-down-right'
  | 'arrow-down'
  | 'arrow-left-circle'
  | 'arrow-left'
  | 'arrow-right-circle'
  | 'arrow-right'
  | 'arrow-up-circle'
  | 'arrow-up-left'
  | 'arrow-up-right'
  | 'arrow-up'
  | 'at-sign'
  | 'award'
  | 'bar-chart-2'
  | 'bar-chart'
  | 'battery-charging'
  | 'battery'
  | 'bell-off'
  | 'bell'
  | 'bluetooth'
  | 'bold'
  | 'book-open'
  | 'book'
  | 'bookmark'
  | 'box'
  | 'briefcase'
  | 'calendar'
  | 'camera-off'
  | 'camera'
  | 'cast'
  | 'check-circle'
  | 'check-square'
  | 'check'
  | 'chevron-down'
  | 'chevron-left'
  | 'chevron-right'
  | 'chevron-up'
  | 'chevrons-down'
  | 'chevrons-left'
  | 'chevrons-right'
  | 'chevrons-up'
  | 'chrome'
  | 'circle'
  | 'clipboard'
  | 'clock'
  | 'cloud-drizzle'
  | 'cloud-lightning'
  | 'cloud-off'
  | 'cloud-rain'
  | 'cloud-snow'
  | 'cloud'
  | 'code'
  | 'codepen'
  | 'codesandbox'
  | 'coffee'
  | 'columns'
  | 'command'
  | 'compass'
  | 'copy'
  | 'corner-down-left'
  | 'corner-down-right'
  | 'corner-left-down'
  | 'corner-left-up'
  | 'corner-right-down'
  | 'corner-right-up'
  | 'corner-up-left'
  | 'corner-up-right'
  | 'cpu'
  | 'credit-card'
  | 'crop'
  | 'crosshair'
  | 'database'
  | 'delete'
  | 'disc'
  | 'divide-circle'
  | 'divide-square'
  | 'divide'
  | 'dollar-sign'
  | 'download-cloud'
  | 'download'
  | 'dribbble'
  | 'droplet'
  | 'edit-2'
  | 'edit-3'
  | 'edit'
  | 'external-link'
  | 'eye-off'
  | 'eye'
  | 'facebook'
  | 'fast-forward'
  | 'feather'
  | 'figma'
  | 'file-minus'
  | 'file-plus'
  | 'file-text'
  | 'file'
  | 'film'
  | 'filter'
  | 'flag'
  | 'folder-minus'
  | 'folder-plus'
  | 'folder'
  | 'framer'
  | 'frown'
  | 'gift'
  | 'git-branch'
  | 'git-commit'
  | 'git-merge'
  | 'git-pull-request'
  | 'github'
  | 'gitlab'
  | 'globe'
  | 'grid'
  | 'hard-drive'
  | 'hash'
  | 'headphones'
  | 'heart'
  | 'help-circle'
  | 'hexagon'
  | 'home'
  | 'image'
  | 'inbox'
  | 'info'
  | 'instagram'
  | 'italic'
  | 'key'
  | 'layers'
  | 'layout'
  | 'life-buoy'
  | 'link-2'
  | 'link'
  | 'linkedin'
  | 'list'
  | 'loader'
  | 'lock'
  | 'log-in'
  | 'log-out'
  | 'mail'
  | 'map-pin'
  | 'map'
  | 'maximize-2'
  | 'maximize'
  | 'meh'
  | 'menu'
  | 'message-circle'
  | 'message-square'
  | 'mic-off'
  | 'mic'
  | 'minimize-2'
  | 'minimize'
  | 'minus-circle'
  | 'minus-square'
  | 'minus'
  | 'monitor'
  | 'moon'
  | 'more-horizontal'
  | 'more-vertical'
  | 'mouse-pointer'
  | 'move'
  | 'music'
  | 'navigation-2'
  | 'navigation'
  | 'octagon'
  | 'package'
  | 'paperclip'
  | 'pause-circle'
  | 'pause'
  | 'pen-tool'
  | 'percent'
  | 'phone-call'
  | 'phone-forwarded'
  | 'phone-incoming'
  | 'phone-missed'
  | 'phone-off'
  | 'phone-outgoing'
  | 'phone'
  | 'pie-chart'
  | 'play-circle'
  | 'play'
  | 'plus-circle'
  | 'plus-square'
  | 'plus'
  | 'pocket'
  | 'power'
  | 'printer'
  | 'radio'
  | 'refresh-ccw'
  | 'refresh-cw'
  | 'repeat'
  | 'rewind'
  | 'rotate-ccw'
  | 'rotate-cw'
  | 'rss'
  | 'save'
  | 'scissors'
  | 'search'
  | 'send'
  | 'server'
  | 'settings'
  | 'share-2'
  | 'share'
  | 'shield-off'
  | 'shield'
  | 'shopping-bag'
  | 'shopping-cart'
  | 'shuffle'
  | 'sidebar'
  | 'skip-back'
  | 'skip-forward'
  | 'slack'
  | 'slash'
  | 'sliders'
  | 'smartphone'
  | 'smile'
  | 'speaker'
  | 'square'
  | 'star'
  | 'stop-circle'
  | 'sun'
  | 'sunrise'
  | 'sunset'
  | 'table'
  | 'tablet'
  | 'tag'
  | 'target'
  | 'terminal'
  | 'thermometer'
  | 'thumbs-down'
  | 'thumbs-up'
  | 'toggle-left'
  | 'toggle-right'
  | 'tool'
  | 'trash-2'
  | 'trash'
  | 'trello'
  | 'trending-down'
  | 'trending-up'
  | 'triangle'
  | 'truck'
  | 'tv'
  | 'twitch'
  | 'twitter'
  | 'type'
  | 'umbrella'
  | 'underline'
  | 'unlock'
  | 'upload-cloud'
  | 'upload'
  | 'user-check'
  | 'user-minus'
  | 'user-plus'
  | 'user-x'
  | 'user'
  | 'users'
  | 'video-off'
  | 'video'
  | 'voicemail'
  | 'volume-1'
  | 'volume-2'
  | 'volume-x'
  | 'volume'
  | 'watch'
  | 'wifi-off'
  | 'wifi'
  | 'wind'
  | 'x-circle'
  | 'x-octagon'
  | 'x-square'
  | 'x'
  | 'youtube'
  | 'zap-off'
  | 'zap'
  | 'zoom-in'
  | 'zoom-out';

const withIcon = (Component: React.ComponentType<any>) => {
  return (props: { css?: CSSInterpolation } & React.ComponentPropsWithoutRef<'svg'>) => {
    const { css, ...restProps } = props;
    return <Component css={css} {...restProps} />;
  };
};

export const Activity = withIcon(IconComponents.Activity);
export const Airplay = withIcon(IconComponents.Airplay);
export const AlertCircle = withIcon(IconComponents.AlertCircle);
export const AlertOctagon = withIcon(IconComponents.AlertOctagon);
export const AlertTriangle = withIcon(IconComponents.AlertTriangle);
export const AlignCenter = withIcon(IconComponents.AlignCenter);
export const AlignJustify = withIcon(IconComponents.AlignJustify);
export const AlignLeft = withIcon(IconComponents.AlignLeft);
export const AlignRight = withIcon(IconComponents.AlignRight);
export const Anchor = withIcon(IconComponents.Anchor);
export const Aperture = withIcon(IconComponents.Aperture);
export const Archive = withIcon(IconComponents.Archive);
export const ArrowDownCircle = withIcon(IconComponents.ArrowDownCircle);
export const ArrowDownLeft = withIcon(IconComponents.ArrowDownLeft);
export const ArrowDownRight = withIcon(IconComponents.ArrowDownRight);
export const ArrowDown = withIcon(IconComponents.ArrowDown);
export const ArrowLeftCircle = withIcon(IconComponents.ArrowLeftCircle);
export const ArrowLeft = withIcon(IconComponents.ArrowLeft);
export const ArrowRightCircle = withIcon(IconComponents.ArrowRightCircle);
export const ArrowRight = withIcon(IconComponents.ArrowRight);
export const ArrowUpCircle = withIcon(IconComponents.ArrowUpCircle);
export const ArrowUpLeft = withIcon(IconComponents.ArrowUpLeft);
export const ArrowUpRight = withIcon(IconComponents.ArrowUpRight);
export const ArrowUp = withIcon(IconComponents.ArrowUp);
export const AtSign = withIcon(IconComponents.AtSign);
export const Award = withIcon(IconComponents.Award);
export const BarChart2 = withIcon(IconComponents.BarChart2);
export const BarChart = withIcon(IconComponents.BarChart);
export const BatteryCharging = withIcon(IconComponents.BatteryCharging);
export const Battery = withIcon(IconComponents.Battery);
export const BellOff = withIcon(IconComponents.BellOff);
export const Bell = withIcon(IconComponents.Bell);
export const Bluetooth = withIcon(IconComponents.Bluetooth);
export const Bold = withIcon(IconComponents.Bold);
export const BookOpen = withIcon(IconComponents.BookOpen);
export const Book = withIcon(IconComponents.Book);
export const Bookmark = withIcon(IconComponents.Bookmark);
export const Box = withIcon(IconComponents.Box);
export const Briefcase = withIcon(IconComponents.Briefcase);
export const Calendar = withIcon(IconComponents.Calendar);
export const CameraOff = withIcon(IconComponents.CameraOff);
export const Camera = withIcon(IconComponents.Camera);
export const Cast = withIcon(IconComponents.Cast);
export const CheckCircle = withIcon(IconComponents.CheckCircle);
export const CheckSquare = withIcon(IconComponents.CheckSquare);
export const Check = withIcon(IconComponents.Check);
export const ChevronDown = withIcon(IconComponents.ChevronDown);
export const ChevronLeft = withIcon(IconComponents.ChevronLeft);
export const ChevronRight = withIcon(IconComponents.ChevronRight);
export const ChevronUp = withIcon(IconComponents.ChevronUp);
export const ChevronsDown = withIcon(IconComponents.ChevronsDown);
export const ChevronsLeft = withIcon(IconComponents.ChevronsLeft);
export const ChevronsRight = withIcon(IconComponents.ChevronsRight);
export const ChevronsUp = withIcon(IconComponents.ChevronsUp);
export const Chrome = withIcon(IconComponents.Chrome);
export const Circle = withIcon(IconComponents.Circle);
export const Clipboard = withIcon(IconComponents.Clipboard);
export const Clock = withIcon(IconComponents.Clock);
export const CloudDrizzle = withIcon(IconComponents.CloudDrizzle);
export const CloudLightning = withIcon(IconComponents.CloudLightning);
export const CloudOff = withIcon(IconComponents.CloudOff);
export const CloudRain = withIcon(IconComponents.CloudRain);
export const CloudSnow = withIcon(IconComponents.CloudSnow);
export const Cloud = withIcon(IconComponents.Cloud);
export const Code = withIcon(IconComponents.Code);
export const Codepen = withIcon(IconComponents.Codepen);
export const Codesandbox = withIcon(IconComponents.Codesandbox);
export const Coffee = withIcon(IconComponents.Coffee);
export const Columns = withIcon(IconComponents.Columns);
export const Command = withIcon(IconComponents.Command);
export const Compass = withIcon(IconComponents.Compass);
export const Copy = withIcon(IconComponents.Copy);
export const CornerDownLeft = withIcon(IconComponents.CornerDownLeft);
export const CornerDownRight = withIcon(IconComponents.CornerDownRight);
export const CornerLeftDown = withIcon(IconComponents.CornerLeftDown);
export const CornerLeftUp = withIcon(IconComponents.CornerLeftUp);
export const CornerRightDown = withIcon(IconComponents.CornerRightDown);
export const CornerRightUp = withIcon(IconComponents.CornerRightUp);
export const CornerUpLeft = withIcon(IconComponents.CornerUpLeft);
export const CornerUpRight = withIcon(IconComponents.CornerUpRight);
export const Cpu = withIcon(IconComponents.Cpu);
export const CreditCard = withIcon(IconComponents.CreditCard);
export const Crop = withIcon(IconComponents.Crop);
export const Crosshair = withIcon(IconComponents.Crosshair);
export const Database = withIcon(IconComponents.Database);
export const Delete = withIcon(IconComponents.Delete);
export const Disc = withIcon(IconComponents.Disc);
export const DollarSign = withIcon(IconComponents.DollarSign);
export const DownloadCloud = withIcon(IconComponents.DownloadCloud);
export const Download = withIcon(IconComponents.Download);
export const Dribbble = withIcon(IconComponents.Dribbble);
export const Droplet = withIcon(IconComponents.Droplet);
export const Edit2 = withIcon(IconComponents.Edit2);
export const Edit3 = withIcon(IconComponents.Edit3);
export const Edit = withIcon(IconComponents.Edit);
export const ExternalLink = withIcon(IconComponents.ExternalLink);
export const EyeOff = withIcon(IconComponents.EyeOff);
export const Eye = withIcon(IconComponents.Eye);
export const Facebook = withIcon(IconComponents.Facebook);
export const FastForward = withIcon(IconComponents.FastForward);
export const Feather = withIcon(IconComponents.Feather);
export const Figma = withIcon(IconComponents.Figma);
export const FileMinus = withIcon(IconComponents.FileMinus);
export const FilePlus = withIcon(IconComponents.FilePlus);
export const FileText = withIcon(IconComponents.FileText);
export const File = withIcon(IconComponents.File);
export const Film = withIcon(IconComponents.Film);
export const Filter = withIcon(IconComponents.Filter);
export const Flag = withIcon(IconComponents.Flag);
export const FolderMinus = withIcon(IconComponents.FolderMinus);
export const FolderPlus = withIcon(IconComponents.FolderPlus);
export const Folder = withIcon(IconComponents.Folder);
export const Framer = withIcon(IconComponents.Framer);
export const Frown = withIcon(IconComponents.Frown);
export const Gift = withIcon(IconComponents.Gift);
export const GitBranch = withIcon(IconComponents.GitBranch);
export const GitCommit = withIcon(IconComponents.GitCommit);
export const GitMerge = withIcon(IconComponents.GitMerge);
export const GitPullRequest = withIcon(IconComponents.GitPullRequest);
export const GitHub = withIcon(IconComponents.GitHub);
export const Gitlab = withIcon(IconComponents.Gitlab);
export const Globe = withIcon(IconComponents.Globe);
export const Grid = withIcon(IconComponents.Grid);
export const HardDrive = withIcon(IconComponents.HardDrive);
export const Hash = withIcon(IconComponents.Hash);
export const Headphones = withIcon(IconComponents.Headphones);
export const Heart = withIcon(IconComponents.Heart);
export const HelpCircle = withIcon(IconComponents.HelpCircle);
export const Hexagon = withIcon(IconComponents.Hexagon);
export const Home = withIcon(IconComponents.Home);
export const Image = withIcon(IconComponents.Image);
export const Inbox = withIcon(IconComponents.Inbox);
export const Info = withIcon(IconComponents.Info);
export const Instagram = withIcon(IconComponents.Instagram);
export const Italic = withIcon(IconComponents.Italic);
export const Key = withIcon(IconComponents.Key);
export const Layers = withIcon(IconComponents.Layers);
export const Layout = withIcon(IconComponents.Layout);
export const LifeBuoy = withIcon(IconComponents.LifeBuoy);
export const Link2 = withIcon(IconComponents.Link2);
export const Link = withIcon(IconComponents.Link);
export const Linkedin = withIcon(IconComponents.Linkedin);
export const List = withIcon(IconComponents.List);
export const Loader = withIcon(IconComponents.Loader);
export const Lock = withIcon(IconComponents.Lock);
export const LogIn = withIcon(IconComponents.LogIn);
export const LogOut = withIcon(IconComponents.LogOut);
export const Mail = withIcon(IconComponents.Mail);
export const MapPin = withIcon(IconComponents.MapPin);
export const Map = withIcon(IconComponents.Map);
export const Maximize2 = withIcon(IconComponents.Maximize2);
export const Maximize = withIcon(IconComponents.Maximize);
export const Meh = withIcon(IconComponents.Meh);
export const Menu = withIcon(IconComponents.Menu);
export const MessageCircle = withIcon(IconComponents.MessageCircle);
export const MessageSquare = withIcon(IconComponents.MessageSquare);
export const MicOff = withIcon(IconComponents.MicOff);
export const Mic = withIcon(IconComponents.Mic);
export const Minimize2 = withIcon(IconComponents.Minimize2);
export const Minimize = withIcon(IconComponents.Minimize);
export const MinusCircle = withIcon(IconComponents.MinusCircle);
export const MinusSquare = withIcon(IconComponents.MinusSquare);
export const Minus = withIcon(IconComponents.Minus);
export const Monitor = withIcon(IconComponents.Monitor);
export const Moon = withIcon(IconComponents.Moon);
export const MoreHorizontal = withIcon(IconComponents.MoreHorizontal);
export const MoreVertical = withIcon(IconComponents.MoreVertical);
export const MousePointer = withIcon(IconComponents.MousePointer);
export const Move = withIcon(IconComponents.Move);
export const Music = withIcon(IconComponents.Music);
export const Navigation2 = withIcon(IconComponents.Navigation2);
export const Navigation = withIcon(IconComponents.Navigation);
export const Octagon = withIcon(IconComponents.Octagon);
export const Package = withIcon(IconComponents.Package);
export const Paperclip = withIcon(IconComponents.Paperclip);
export const PauseCircle = withIcon(IconComponents.PauseCircle);
export const Pause = withIcon(IconComponents.Pause);
export const PenTool = withIcon(IconComponents.PenTool);
export const Percent = withIcon(IconComponents.Percent);
export const PhoneCall = withIcon(IconComponents.PhoneCall);
export const PhoneForwarded = withIcon(IconComponents.PhoneForwarded);
export const PhoneIncoming = withIcon(IconComponents.PhoneIncoming);
export const PhoneMissed = withIcon(IconComponents.PhoneMissed);
export const PhoneOff = withIcon(IconComponents.PhoneOff);
export const PhoneOutgoing = withIcon(IconComponents.PhoneOutgoing);
export const Phone = withIcon(IconComponents.Phone);
export const PieChart = withIcon(IconComponents.PieChart);
export const PlayCircle = withIcon(IconComponents.PlayCircle);
export const Play = withIcon(IconComponents.Play);
export const PlusCircle = withIcon(IconComponents.PlusCircle);
export const PlusSquare = withIcon(IconComponents.PlusSquare);
export const Plus = withIcon(IconComponents.Plus);
export const Pocket = withIcon(IconComponents.Pocket);
export const Power = withIcon(IconComponents.Power);
export const Printer = withIcon(IconComponents.Printer);
export const Radio = withIcon(IconComponents.Radio);
export const RefreshCcw = withIcon(IconComponents.RefreshCcw);
export const RefreshCw = withIcon(IconComponents.RefreshCw);
export const Repeat = withIcon(IconComponents.Repeat);
export const Rewind = withIcon(IconComponents.Rewind);
export const RotateCcw = withIcon(IconComponents.RotateCcw);
export const RotateCw = withIcon(IconComponents.RotateCw);
export const Rss = withIcon(IconComponents.Rss);
export const Save = withIcon(IconComponents.Save);
export const Scissors = withIcon(IconComponents.Scissors);
export const Search = withIcon(IconComponents.Search);
export const Send = withIcon(IconComponents.Send);
export const Server = withIcon(IconComponents.Server);
export const Settings = withIcon(IconComponents.Settings);
export const Share2 = withIcon(IconComponents.Share2);
export const Share = withIcon(IconComponents.Share);
export const ShieldOff = withIcon(IconComponents.ShieldOff);
export const Shield = withIcon(IconComponents.Shield);
export const ShoppingBag = withIcon(IconComponents.ShoppingBag);
export const ShoppingCart = withIcon(IconComponents.ShoppingCart);
export const Shuffle = withIcon(IconComponents.Shuffle);
export const Sidebar = withIcon(IconComponents.Sidebar);
export const SkipBack = withIcon(IconComponents.SkipBack);
export const SkipForward = withIcon(IconComponents.SkipForward);
export const Slack = withIcon(IconComponents.Slack);
export const Slash = withIcon(IconComponents.Slash);
export const Sliders = withIcon(IconComponents.Sliders);
export const Smartphone = withIcon(IconComponents.Smartphone);
export const Smile = withIcon(IconComponents.Smile);
export const Speaker = withIcon(IconComponents.Speaker);
export const Square = withIcon(IconComponents.Square);
export const Star = withIcon(IconComponents.Star);
export const StopCircle = withIcon(IconComponents.StopCircle);
export const Sun = withIcon(IconComponents.Sun);
export const Sunrise = withIcon(IconComponents.Sunrise);
export const Sunset = withIcon(IconComponents.Sunset);
export const Tablet = withIcon(IconComponents.Tablet);
export const Tag = withIcon(IconComponents.Tag);
export const Target = withIcon(IconComponents.Target);
export const Terminal = withIcon(IconComponents.Terminal);
export const Thermometer = withIcon(IconComponents.Thermometer);
export const ThumbsDown = withIcon(IconComponents.ThumbsDown);
export const ThumbsUp = withIcon(IconComponents.ThumbsUp);
export const ToggleLeft = withIcon(IconComponents.ToggleLeft);
export const ToggleRight = withIcon(IconComponents.ToggleRight);
export const Tool = withIcon(IconComponents.Tool);
export const Trash2 = withIcon(IconComponents.Trash2);
export const Trash = withIcon(IconComponents.Trash);
export const Trello = withIcon(IconComponents.Trello);
export const TrendingDown = withIcon(IconComponents.TrendingDown);
export const TrendingUp = withIcon(IconComponents.TrendingUp);
export const Triangle = withIcon(IconComponents.Triangle);
export const Truck = withIcon(IconComponents.Truck);
export const Tv = withIcon(IconComponents.Tv);
export const Twitch = withIcon(IconComponents.Twitch);
export const Twitter = withIcon(IconComponents.Twitter);
export const Type = withIcon(IconComponents.Type);
export const Umbrella = withIcon(IconComponents.Umbrella);
export const Underline = withIcon(IconComponents.Underline);
export const Unlock = withIcon(IconComponents.Unlock);
export const UploadCloud = withIcon(IconComponents.UploadCloud);
export const Upload = withIcon(IconComponents.Upload);
export const UserCheck = withIcon(IconComponents.UserCheck);
export const UserMinus = withIcon(IconComponents.UserMinus);
export const UserPlus = withIcon(IconComponents.UserPlus);
export const UserX = withIcon(IconComponents.UserX);
export const User = withIcon(IconComponents.User);
export const Users = withIcon(IconComponents.Users);
export const VideoOff = withIcon(IconComponents.VideoOff);
export const Video = withIcon(IconComponents.Video);
export const Voicemail = withIcon(IconComponents.Voicemail);
export const Volume1 = withIcon(IconComponents.Volume1);
export const Volume2 = withIcon(IconComponents.Volume2);
export const VolumeX = withIcon(IconComponents.VolumeX);
export const Volume = withIcon(IconComponents.Volume);
export const Watch = withIcon(IconComponents.Watch);
export const WifiOff = withIcon(IconComponents.WifiOff);
export const Wifi = withIcon(IconComponents.Wifi);
export const Wind = withIcon(IconComponents.Wind);
export const XCircle = withIcon(IconComponents.XCircle);
export const XOctagon = withIcon(IconComponents.XOctagon);
export const XSquare = withIcon(IconComponents.XSquare);
export const X = withIcon(IconComponents.X);
export const Youtube = withIcon(IconComponents.Youtube);
export const ZapOff = withIcon(IconComponents.ZapOff);
export const Zap = withIcon(IconComponents.Zap);
export const ZoomIn = withIcon(IconComponents.ZoomIn);
export const ZoomOut = withIcon(IconComponents.ZoomOut);
export const HorizontalArrows = withIcon(HorizontalArrowsIcon);
export const VerticalArrows = withIcon(VerticalArrowsIcon);
