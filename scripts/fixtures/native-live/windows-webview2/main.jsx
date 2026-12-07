import React,{useEffect,useLayoutEffect,useRef,useState} from 'react';
import {createRoot} from 'react-dom/client';
import {Button,Dialog,Field,Slider,Tabs} from '@deziro/ui-react/controls';
import {ThemeRoot} from '@deziro/ui-react/theme';
import preset from '@deziro/ui-react/recipes/macos.json';
import '@deziro/ui-react/styles/core.css';

const now = () => document.activeElement?.id || document.activeElement?.textContent?.trim();
const log = (event, more={}) => fetch('/event', {method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify({event, focus:now(), ...more})});
const tabs=[
  {id:'current',label:'Current view',panel:'Current panel'},
  {id:'recent',label:'Recent view',panel:'Recent panel'},
];

function App(){
  const [mode,setMode]=useState('light');
  const [value,setValue]=useState('');
  const [open,setOpen]=useState(false);
  const [density,setDensity]=useState(40);
  const [tab,setTab]=useState('current');
  const input=useRef(null);
  const cancel=useRef(null);
  const composing=useRef(false);
  useEffect(()=>{
    log('ready',{agent:navigator.userAgent,preset:preset.id});
    let pending=false;
    const timer=setInterval(async()=>{
      if(pending)return;
      pending=true;
      try{const reply=await fetch('/mode',{cache:'no-store'});setMode(await reply.text());}
      finally{pending=false;}
    },70);
    return()=>clearInterval(timer);
  },[]);
  useLayoutEffect(()=>{
    const field=input.current;
    log('mode',{mode,composing:composing.current,value:field.value,selected:[field.selectionStart,field.selectionEnd]});
  },[mode]);
  useEffect(()=>{log('dialog',{open})},[open]);
  return <>
    <ThemeRoot theme={{...preset.modes[mode], mode}}>
      <h1>WebView2 Pinyin fixture</h1>
      <Field ref={input} autoFocus id="composition" label="Composition target" value={value}
        description="Type nihao using Microsoft Pinyin"
        onChange={event=>setValue(event.target.value)}
        onCompositionStart={event=>{composing.current=true; log('compositionstart',{text:event.data});}}
        onCompositionUpdate={event=>log('compositionupdate',{text:event.data})}
        onCompositionEnd={event=>{composing.current=false; log('compositionend',{text:event.data});}}
        onKeyDown={event=>{if(event.key==='Enter')log('enter',{composing:event.nativeEvent.isComposing});}}
        onInput={event=>log('input',{value:event.target.value,composing: event.nativeEvent.isComposing})} />
      <Button id="opener" onClick={()=>setOpen(true)}>Open confirmation</Button>
      <Dialog open={open} title="IME confirmation" onDismiss={()=>setOpen(false)} initialFocus={cancel}>
        <Button id="cancel" ref={cancel} onClick={()=>setOpen(false)}>Cancel confirmation</Button>
      </Dialog>
      <label htmlFor="density">Reading density</label>
      <Slider id="density" aria-label="Reading density" min={10} max={80} value={density}
          onChange={event=>setDensity(event.target.valueAsNumber)}/>
      <Tabs label="Section tabs" tabs={tabs} value={tab} onChange={setTab}/>
    </ThemeRoot>
    <ThemeRoot theme={{...preset.modes.light,mode:'light'}}>
      <Field readOnly id="sibling" label="Sibling input" value="Peer input is unchanged"/>
    </ThemeRoot>
  </>;
}
createRoot(document.getElementById('app')).render(<App/>);
