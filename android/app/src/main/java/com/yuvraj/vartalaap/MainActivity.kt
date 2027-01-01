package com.yuvraj.vartalaap

import android.Manifest
import android.content.pm.PackageManager
import android.os.Bundle
import android.view.WindowManager
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.core.content.ContextCompat
import com.yuvraj.vartalaap.ui.VartalaapApp
import com.yuvraj.vartalaap.viewmodel.VartalaapController

class MainActivity : ComponentActivity() {
    private lateinit var controller: VartalaapController
    private var hasMicPermission by mutableStateOf(false)

    private val requestMicLauncher = registerForActivityResult(
        ActivityResultContracts.RequestPermission()
    ) { granted ->
        hasMicPermission = granted
        if (granted) {
            controller.toggleHandsFree()
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()

        controller = VartalaapController(this)
        hasMicPermission = ContextCompat.checkSelfPermission(
            this,
            Manifest.permission.RECORD_AUDIO
        ) == PackageManager.PERMISSION_GRANTED

        setContent {
            val uiState by controller.uiState.collectAsState()
            LaunchedEffect(uiState.sessionActive) {
                if (uiState.sessionActive) {
                    window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
                } else {
                    window.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
                }
            }

            VartalaapApp(
                controller = controller,
                hasMicPermission = hasMicPermission,
                onRequestMicPermission = {
                    requestMicLauncher.launch(Manifest.permission.RECORD_AUDIO)
                }
            )
        }
    }

    override fun onDestroy() {
        super.onDestroy()
        controller.destroy()
    }
}
